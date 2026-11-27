/**
 * LMS EduPlatform - Global JavaScript Module
 * Clean, modular architecture for UI interactions, modals, and toasts.
 */

// 1. Initialize Tailwind Config with Institutional Brand Palette
if (typeof tailwind !== 'undefined') {
  tailwind.config = {
    theme: {
      extend: {
        colors: {
          brand: {
            dark: '#123F36',
            primary: '#2A6B5C',
            primaryDark: '#123F36',
            gold: '#C49A45',
            goldDark: '#9E782F',
            sand: '#E8DCC4',
            cream: '#F9F6F0',
            border: '#DDD4C0',
            surface: '#FFFFFF',
            muted: '#52665F',
            sage: 'rgb(143, 162, 138)',
            sageLight: 'rgb(199, 211, 192)',
          }
        },
        fontFamily: {
          sans: ['Lexend', 'Plus Jakarta Sans', 'system-ui', '-apple-system', 'sans-serif'],
          edu: ['Lexend', 'Plus Jakarta Sans', 'system-ui', '-apple-system', 'sans-serif'],
        }
      }
    }
  };
}

// 2. Mobile Sidebar Drawer Handlers
function openMobileSidebar() {
  const sidebar = document.getElementById('sidebar');
  const backdrop = document.getElementById('sidebarBackdrop');
  if (sidebar) {
    sidebar.classList.remove('-translate-x-full');
    sidebar.classList.add('translate-x-0');
  }
  if (backdrop) {
    backdrop.classList.remove('hidden');
  }
  document.body.classList.add('overflow-hidden');
}

function closeMobileSidebar() {
  const sidebar = document.getElementById('sidebar');
  const backdrop = document.getElementById('sidebarBackdrop');
  if (sidebar) {
    sidebar.classList.add('-translate-x-full');
    sidebar.classList.remove('translate-x-0');
  }
  if (backdrop) {
    backdrop.classList.add('hidden');
  }
  document.body.classList.remove('overflow-hidden');
}

// 3. User Profile Dropdown Handlers
function toggleProfileDropdown(btn) {
  const container = btn.closest('.profile-dropdown-container');
  if (!container) return;
  const dropdown = container.querySelector('.profile-dropdown');
  if (!dropdown) return;
  const isHidden = dropdown.classList.contains('hidden');
  
  // Close any other open dropdowns first
  document.querySelectorAll('.profile-dropdown').forEach(d => d.classList.add('hidden'));
  
  if (isHidden) {
    dropdown.classList.remove('hidden');
  }
}

// 4. Logout Confirmation Modal Handlers
function openLogoutModal() {
  document.querySelectorAll('.profile-dropdown').forEach(d => d.classList.add('hidden'));
  const modal = document.getElementById('logoutConfirmModal');
  if (modal) {
    modal.classList.remove('hidden');
  }
}

function closeLogoutModal() {
  const modal = document.getElementById('logoutConfirmModal');
  if (modal) {
    modal.classList.add('hidden');
  }
}

function confirmLogout() {
  closeLogoutModal();
  showToast('Sesi Berakhir', 'Mengalihkan ke halaman login...', 'info');
  setTimeout(() => {
    // Detect if we are inside admin directory or root
    const isInAdmin = window.location.pathname.includes('/admin/') || window.location.href.includes('/admin/');
    window.location.href = isInAdmin ? '../login.html' : 'login.html';
  }, 700);
}

// 5. Generic Delete Confirmation Modal Handlers
let pendingDeleteCallback = null;

function openDeleteModal(title, itemName, onConfirm) {
  const modal = document.getElementById('deleteConfirmModal');
  const titleEl = document.getElementById('deleteModalTitle');
  const targetEl = document.getElementById('deleteItemTarget');
  
  if (titleEl) titleEl.textContent = title || 'Konfirmasi Penghapusan';
  if (targetEl) targetEl.textContent = itemName || 'data ini';
  pendingDeleteCallback = onConfirm;
  
  if (modal) {
    modal.classList.remove('hidden');
  }
}

function closeDeleteModal() {
  const modal = document.getElementById('deleteConfirmModal');
  if (modal) {
    modal.classList.add('hidden');
  }
  pendingDeleteCallback = null;
}

function confirmDelete() {
  if (typeof pendingDeleteCallback === 'function') {
    pendingDeleteCallback();
  }
  closeDeleteModal();
}

// 6. Administrator Profile Modal Handlers
function openProfileModal() {
  document.querySelectorAll('.profile-dropdown').forEach(d => d.classList.add('hidden'));
  const modal = document.getElementById('profileModal');
  if (modal) {
    modal.classList.remove('hidden');
  }
}

function closeProfileModal() {
  const modal = document.getElementById('profileModal');
  if (modal) {
    modal.classList.add('hidden');
  }
}

function handleSaveProfile(e) {
  if (e) e.preventDefault();
  const btn = document.getElementById('saveProfileBtn');
  const text = document.getElementById('saveProfileText');
  const loader = document.getElementById('saveProfileLoader');

  if (btn) btn.disabled = true;
  if (text) text.textContent = 'Menyimpan...';
  if (loader) loader.classList.remove('hidden');

  setTimeout(() => {
    if (loader) loader.classList.add('hidden');
    if (text) text.textContent = 'Tersimpan';

    setTimeout(() => {
      closeProfileModal();
      if (btn) btn.disabled = false;
      if (text) text.textContent = 'Simpan Perubahan';
      showToast('Profil Diperbarui', 'Data profil administrator berhasil disimpan.', 'success');
    }, 500);
  }, 700);
}

// 7. Dynamic Fixed Top-Right Toast Notifications
function showToast(title, message, type = 'success') {
  let container = document.getElementById('toastContainer');
  if (!container) {
    container = document.createElement('div');
    container.id = 'toastContainer';
    container.className = 'fixed top-5 right-5 z-50 flex flex-col gap-2 max-w-sm w-full pointer-events-none';
    document.body.appendChild(container);
  }

  const toast = document.createElement('div');
  toast.className = 'pointer-events-auto flex items-start gap-3 p-3.5 rounded-lg border bg-white shadow-md transition-all duration-300 transform translate-x-8 opacity-0';

  let borderClass = 'border-brand-border';
  let iconMarkup = '<i data-lucide="check-circle" class="w-4 h-4 text-emerald-700 flex-shrink-0 mt-0.5"></i>';

  if (type === 'success') {
    borderClass = 'border-emerald-300';
    iconMarkup = '<i data-lucide="check-circle" class="w-4 h-4 text-emerald-700 flex-shrink-0 mt-0.5"></i>';
  } else if (type === 'error') {
    borderClass = 'border-red-300';
    iconMarkup = '<i data-lucide="alert-circle" class="w-4 h-4 text-red-600 flex-shrink-0 mt-0.5"></i>';
  } else if (type === 'info') {
    borderClass = 'border-brand-primary/40';
    iconMarkup = '<i data-lucide="info" class="w-4 h-4 text-brand-primary flex-shrink-0 mt-0.5"></i>';
  }

  toast.classList.add(borderClass);

  toast.innerHTML = `
    ${iconMarkup}
    <div class="flex-1 min-w-0">
      <p class="text-xs font-bold text-brand-dark leading-tight">${title}</p>
      <p class="text-[11px] text-brand-muted mt-0.5 leading-relaxed">${message}</p>
    </div>
    <button type="button" onclick="this.parentElement.remove()" class="p-1 rounded text-brand-muted hover:text-brand-dark" aria-label="Tutup notifikasi">
      <i data-lucide="x" class="w-3.5 h-3.5"></i>
    </button>
  `;

  container.appendChild(toast);
  if (typeof lucide !== 'undefined') {
    lucide.createIcons({ root: toast });
  }

  requestAnimationFrame(() => {
    toast.classList.remove('translate-x-8', 'opacity-0');
    toast.classList.add('translate-x-0', 'opacity-100');
  });

  setTimeout(() => {
    toast.classList.remove('translate-x-0', 'opacity-100');
    toast.classList.add('translate-x-8', 'opacity-0');
    setTimeout(() => toast.remove(), 300);
  }, 3500);
}

// 8. Global Event Listeners (Escape key and Click Outside)
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') {
    closeMobileSidebar();
    document.querySelectorAll('.profile-dropdown').forEach(d => d.classList.add('hidden'));
    document.querySelectorAll('.app-modal').forEach(m => m.classList.add('hidden'));
    if (typeof closeUserModal === 'function') closeUserModal();
    if (typeof closeAcademicModal === 'function') closeAcademicModal();
    if (typeof closeCourseModal === 'function') closeCourseModal();
  }
});

document.addEventListener('click', (e) => {
  if (!e.target.closest('.profile-dropdown-container')) {
    document.querySelectorAll('.profile-dropdown').forEach(d => d.classList.add('hidden'));
  }
});

// 9. Document Ready Initialization
document.addEventListener('DOMContentLoaded', () => {
  if (typeof lucide !== 'undefined') {
    lucide.createIcons();
  }
});
