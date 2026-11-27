"""
Sistem Runner Migrasi Basis Data PostgreSQL LMS
Menjalankan berkas migrasi SQL secara berurutan dan mengelola skema database.
"""

import os
import glob
import sys

def get_db_config():
    config = {
        'host': os.environ.get('DB_HOST', '127.0.0.1'),
        'port': int(os.environ.get('DB_PORT', 5432)),
        'dbname': os.environ.get('DB_NAME', 'lms_db'),
        'user': os.environ.get('DB_USER', 'postgres'),
        'password': os.environ.get('DB_PASSWORD', 'postgres'),
    }
    
    # Baca berkas .env jika ada
    env_file = os.path.join(os.path.dirname(os.path.dirname(__file__)), '.env')
    if os.path.exists(env_file):
        with open(env_file, 'r', encoding='utf-8') as f:
            for line in f:
                line = line.strip()
                if line and not line.startswith('#') and '=' in line:
                    k, v = line.split('=', 1)
                    k, v = k.strip(), v.strip()
                    if k == 'DB_HOST': config['host'] = v
                    elif k == 'DB_PORT': config['port'] = int(v)
                    elif k == 'DB_NAME': config['dbname'] = v
                    elif k == 'DB_USER': config['user'] = v
                    elif k == 'DB_PASSWORD': config['password'] = v
    return config

def run_migrations():
    base_dir = os.path.dirname(__file__)
    migration_dir = os.path.join(base_dir, 'migrations')
    seed_dir = os.path.join(base_dir, 'seeds')

    migration_files = sorted(glob.glob(os.path.join(migration_dir, '*.sql')))
    seed_files = sorted(glob.glob(os.path.join(seed_dir, '*.sql')))

    print("=================================================================")
    print("           LMS Database Migration Runner (PostgreSQL)            ")
    print("=================================================================")
    
    # Cek driver PostgreSQL
    driver = None
    try:
        import psycopg2
        driver = 'psycopg2'
    except ImportError:
        try:
            import psycopg
            driver = 'psycopg'
        except ImportError:
            pass

    if not driver:
        print("\n[PEMBERITAHUAN DRIVER]")
        print("Driver PostgreSQL Python (psycopg2 / psycopg) belum terpasang.")
        print("Untuk menjalankan migrasi langsung melalui Python, jalankan:")
        print("    pip install psycopg2-binary")
        print("\nAtau Anda dapat mengeksekusi langsung berkas master schema menggunakan psql:")
        print("    psql -h 127.0.0.1 -U postgres -d lms_db -f database/schema.sql")
        print("\nBerkas migrasi yang tersedia:")
        for mf in migration_files:
            print(f"  - {os.path.basename(mf)}")
        for sf in seed_files:
            print(f"  - {os.path.basename(sf)} (Seed)")
        print("=================================================================")
        return

    config = get_db_config()
    print(f"Menghubungkan ke basis data: {config['user']}@{config['host']}:{config['port']}/{config['dbname']}...")

    try:
        if driver == 'psycopg2':
            import psycopg2
            conn = psycopg2.connect(
                host=config['host'],
                port=config['port'],
                dbname=config['dbname'],
                user=config['user'],
                password=config['password']
            )
        else:
            import psycopg
            conn = psycopg.connect(
                f"host={config['host']} port={config['port']} dbname={config['dbname']} user={config['user']} password={config['password']}"
            )
        
        conn.autocommit = False
        cur = conn.cursor()

        # Buat tabel pencatat migrasi
        cur.execute("""
            CREATE TABLE IF NOT EXISTS schema_migrations (
                id SERIAL PRIMARY KEY,
                filename VARCHAR(255) NOT NULL UNIQUE,
                applied_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
            );
        """)
        conn.commit()

        # Jalankan setiap berkas migrasi
        for mf in migration_files:
            fname = os.path.basename(mf)
            cur.execute("SELECT id FROM schema_migrations WHERE filename = %s;", (fname,))
            if cur.fetchone():
                print(f"[LEWAT] {fname} (sudah pernah diterapkan)")
                continue

            print(f"[MENJALANKAN] {fname}...")
            with open(mf, 'r', encoding='utf-8') as f:
                sql_content = f.read()
            cur.execute(sql_content)
            cur.execute("INSERT INTO schema_migrations (filename) VALUES (%s);", (fname,))
            conn.commit()
            print(f"[BERHASIL] {fname} berhasil diterapkan.")

        # Jalankan seeder
        print("\nMenjalankan Seeder Data Awal...")
        for sf in seed_files:
            fname = os.path.basename(sf)
            print(f"[SEED] {fname}...")
            with open(sf, 'r', encoding='utf-8') as f:
                sql_content = f.read()
            cur.execute(sql_content)
            conn.commit()
            print(f"[BERHASIL] {fname} berhasil diisi.")

        cur.close()
        conn.close()
        print("\n[SELESAI] Seluruh migrasi dan data awal berhasil diterapkan!")

    except Exception as e:
        print(f"\n[ERROR] Terjadi kegagalan saat migrasi: {e}")
        sys.exit(1)

if __name__ == '__main__':
    run_migrations()
