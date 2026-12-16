// AduanFP Frontend Controller (Vanilla JS + Chart.js + Lucide)
let currentUser = null;
let roomsCache = [];
let providersCache = [];
let workersCache = [];
let usersCache = [];
let empStatusesCache = [];
let charts = {};
let liveNotifications = [];
let unreadNotifCount = 0;
let notifSoundEnabled = true;
let notifEventSource = null;

const STATUS_META = {
  menunggu:     { label: 'Menunggu',     cls: 'bg-amber-50 text-amber-700 border-amber-200' },
  ditinjau:     { label: 'Ditinjau',     cls: 'bg-sky-50 text-sky-700 border-sky-200' },
  diproses:     { label: 'Diproses',     cls: 'bg-blue-50 text-blue-700 border-blue-200' },
  perlu_servis: { label: 'Perlu Servis', cls: 'bg-purple-50 text-purple-700 border-purple-200' },
  selesai:      { label: 'Selesai',      cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' },
  ditolak:      { label: 'Ditolak',      cls: 'bg-rose-50 text-rose-700 border-rose-200' },
};

const HANDLING_META = {
  belum_ditentukan: { label: 'Belum Ditentukan', cls: 'bg-slate-100 text-slate-600' },
  atasi_sendiri:    { label: 'Atasi Sendiri',    cls: 'bg-teal-50 text-teal-700 border border-teal-200' },
  perlu_servis:     { label: 'Perlu Servis',     cls: 'bg-orange-50 text-orange-700 border border-orange-200' },
};

const PRIORITY_META = {
  rendah:  { label: 'Rendah',  cls: 'text-slate-600 bg-slate-100' },
  sedang:  { label: 'Sedang',  cls: 'text-blue-700 bg-blue-50' },
  tinggi:  { label: 'Tinggi',  cls: 'text-amber-700 bg-amber-50' },
  darurat: { label: 'Darurat', cls: 'text-rose-700 bg-rose-50 font-bold' },
};

function isStaff() {
  return currentUser && ['admin', 'koordinator', 'teknisi'].includes(currentUser.role);
}
function isAdmin() {
  return currentUser && ['admin', 'koordinator'].includes(currentUser.role);
}

function fmtRupiah(num) {
  return 'Rp ' + Number(num || 0).toLocaleString('id-ID');
}

function fmtDate(iso) {
  if (!iso) return '-';
  const d = new Date(iso);
  return d.toLocaleDateString('id-ID', { day: '2-digit', month: 'short', year: 'numeric' });
}

function esc(str) {
  return String(str || '').replace(/[&<>"']/g, s => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[s]));
}

function badgeStatus(s) {
  const m = STATUS_META[s] || { label: s, cls: 'bg-slate-100 text-slate-700' };
  return `<span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold border ${m.cls}">${m.label}</span>`;
}
function badgeHandling(h) {
  const m = HANDLING_META[h] || { label: h, cls: 'bg-slate-100 text-slate-600' };
  return `<span class="inline-flex items-center px-2.5 py-0.5 rounded-lg text-xs font-medium ${m.cls}">${m.label}</span>`;
}
function badgePriority(p) {
  const m = PRIORITY_META[p] || { label: p, cls: 'bg-slate-100 text-slate-600' };
  return `<span class="inline-flex items-center px-2 py-0.5 rounded-md text-xs font-medium ${m.cls}">${m.label}</span>`;
}

function toast(msg, type = 'success') {
  const c = document.getElementById('toastContainer');
  const el = document.createElement('div');
  const color = type === 'error' ? 'bg-rose-600 text-white' : 'bg-slate-900 text-white';
  el.className = `toast-enter px-4 py-3 rounded-xl shadow-lg text-sm font-medium ${color}`;
  el.textContent = msg;
  c.appendChild(el);
  setTimeout(() => el.remove(), 3500);
}

async function apiFetch(url, opts = {}) {
  const res = await fetch(url, {
    headers: { 'Content-Type': 'application/json', ...(opts.headers || {}) },
    ...opts,
  });
  if (res.status === 401) {
    window.location.href = '/login';
    return null;
  }
  const data = await res.json();
  if (!res.ok) {
    toast(data.error || 'Terjadi kesalahan', 'error');
    throw new Error(data.error || 'API Error');
  }
  return data;
}

function toggleSidebar(open) {
  const sb = document.getElementById('sidebar');
  const bd = document.getElementById('sidebarBackdrop');
  sb.classList.toggle('-translate-x-full', !open);
  bd.classList.toggle('hidden', !open);
}

const VIEW_TITLES = {
  dashboard: 'Dashboard & Ringkasan',
  complaints: 'Daftar Aduan Aktif',
  completed: 'Log Aduan Selesai',
  create: 'Buat Aduan Baru',
  qrcode: 'QR Code Form Publik',
  rooms: 'Master Data Ruang',
  providers: 'Tenaga Servis & Vendor',
  users: 'Pengguna & Role',
};

function navigate(view) {
  document.querySelectorAll('main > section').forEach(s => s.classList.add('hidden'));
  const target = document.getElementById('view-' + view);
  if (target) target.classList.remove('hidden');

  document.querySelectorAll('.nav-item').forEach(btn => {
    btn.classList.toggle('active', btn.dataset.nav === view);
  });
  document.getElementById('pageTitle').textContent = VIEW_TITLES[view] || 'AduanFP';
  toggleSidebar(false);

  if (view === 'dashboard') loadDashboard();
  if (view === 'complaints') loadComplaints();
  if (view === 'completed') loadCompletedLogs();
  if (view === 'create') populateRoomSelect();
  if (view === 'qrcode') initQRCodeView();
  if (view === 'rooms') loadRoomsTable();
  if (view === 'providers') loadProvidersTable();
  if (view === 'users') loadUsersTable();
}

async function logout() {
  await fetch('/api/auth/logout', { method: 'POST' });
  window.location.href = '/login';
}

// --- DASHBOARD ---
async function loadDashboard() {
  const data = await apiFetch('/api/dashboard');
  if (!data) return;
  const s = data.summary;

  const kpis = [
    { label: 'Total Aduan', value: s.total_complaints, sub: `${s.total_rooms} ruang terdaftar`, accent: 'from-blue-600 to-indigo-600', icon: 'layers' },
    { label: 'Menunggu', value: s.pending_count, sub: 'Perlu tindak lanjut', accent: 'from-amber-500 to-orange-500', icon: 'clock' },
    { label: 'Sedang Diproses', value: s.in_progress_count, sub: 'Dikerjakan petugas', accent: 'from-sky-500 to-blue-600', icon: 'loader' },
    { label: 'Atasi Sendiri', value: s.self_handled_count, sub: 'Penanganan internal', accent: 'from-teal-500 to-emerald-600', icon: 'check-circle-2' },
    { label: 'Perlu Servis', value: s.need_service_count, sub: fmtRupiah(s.total_service_cost), accent: 'from-purple-600 to-fuchsia-600', icon: 'wrench' },
    { label: 'Pekerjaan Selesai', value: s.completed_count, sub: `${s.completion_rate.toFixed(1)}% selesai`, accent: 'from-emerald-600 to-green-600', icon: 'award' },
  ];

  document.getElementById('kpiCards').innerHTML = kpis.map(k => `
    <div class="bg-white rounded-2xl border border-slate-200/80 p-4 shadow-sm card-hover">
      <div class="flex items-center justify-between mb-2">
        <span class="text-xs font-semibold text-slate-500">${k.label}</span>
        <div class="w-8 h-8 rounded-xl bg-gradient-to-br ${k.accent} text-white flex items-center justify-center shadow-sm">
          <i data-lucide="${k.icon}" class="w-4 h-4"></i>
        </div>
      </div>
      <div class="font-heading text-2xl font-extrabold text-slate-900">${k.value}</div>
      <div class="text-[11px] text-slate-500 mt-1 truncate">${k.sub}</div>
    </div>
  `).join('');

  renderMonthlyChart(data.monthly_stats || []);
  renderHandlingChart(data.by_handling_type || []);
  renderTechnicianChart(data.technician_stats || []);
  renderRoleChart(data.by_reporter_role || []);
  renderTopRooms(data.top_rooms || []);

  const tbody = document.getElementById('recentTableBody');
  const recent = data.recent_complaints || [];
  tbody.innerHTML = recent.length ? recent.map(c => `
    <tr onclick="openComplaintDetail(${c.id})" class="${c.is_overdue_24h ? 'alarm-row' : 'hover:bg-blue-50/40'} cursor-pointer transition">
      <td class="px-5 py-3">
        <div class="flex flex-wrap items-center gap-1.5">
          <span class="text-xs font-bold text-blue-600">${esc(c.ticket_code)}</span>
          ${c.photo_url ? `<span class="text-[10px] px-1.5 py-0.5 rounded bg-sky-50 text-sky-700 font-semibold">📷 Foto</span>` : ''}
          ${c.is_overdue_24h ? `<span class="alarm-badge text-[10px] px-2 py-0.5 rounded-full bg-rose-600 text-white font-bold">🚨 ALARM &gt;24 JAM</span>` : ''}
        </div>
        <div class="font-medium text-slate-800 line-clamp-1">${esc(c.title)}</div>
      </td>
      <td class="px-4 py-3">
        <div class="text-slate-800 font-medium">${esc(c.reporter_name)}</div>
        <div class="text-xs text-slate-500 capitalize">${esc(c.reporter_role)}</div>
      </td>
      <td class="px-4 py-3">
        <div class="text-slate-800">${esc(c.room_code)}</div>
        <div class="text-xs text-slate-500">${esc(c.room_name)}</div>
      </td>
      <td class="px-4 py-3">${badgeHandling(c.handling_type)}</td>
      <td class="px-4 py-3 text-slate-700 text-xs">${esc(c.service_technician_name || c.service_provider_name || c.assigned_name || '-')}</td>
      <td class="px-4 py-3">${badgeStatus(c.status)}</td>
    </tr>
  `).join('') : `<tr><td colspan="6" class="px-5 py-8 text-center text-slate-400">Belum ada data aduan.</td></tr>`;

  // Tampilkan Alarm SLA > 24 Jam jika ada aduan belum ditangani & tanpa catatan teknisi
  const overdue = data.overdue_alerts || [];
  const alarmBanner = document.getElementById('overdueAlarmBanner');
  if (alarmBanner) {
    if (overdue.length > 0 && isStaff()) {
      const codes = overdue.map(o => o.ticket_code).join(', ');
      document.getElementById('overdueAlarmText').textContent =
        `Ada ${overdue.length} aduan (${codes}) yang sudah lebih dari 24 jam belum ditangani / tanpa catatan teknisi! Mohon segera pastikan ada teknisi yang menangani.`;
      alarmBanner.classList.remove('hidden');

      if (!window.__overdueNotified) {
        window.__overdueNotified = true;
        overdue.forEach(o => {
          const exists = liveNotifications.some(n => n.id === o.id && n.source === 'alarm');
          if (!exists) {
            liveNotifications.unshift({
              id: o.id,
              ticket_code: `🚨 ${o.ticket_code} (>24 JAM)`,
              title: o.title,
              reporter_name: o.reporter_name,
              reporter_role: o.reporter_role,
              room_name: `${o.room_code} - ${o.room_name}`,
              photo_url: o.photo_url,
              source: 'alarm',
            });
            unreadNotifCount += 1;
          }
        });
        updateNotifBadge();
        renderNotifList();
        toast(`🚨 ALARM >24 JAM: ${overdue.length} aduan belum ditangani & tanpa catatan teknisi!`, 'error');
      }
    } else {
      alarmBanner.classList.add('hidden');
    }
  }

  lucide.createIcons();
}

function destroyChart(key) {
  if (charts[key]) {
    charts[key].destroy();
    delete charts[key];
  }
}

function renderMonthlyChart(stats) {
  destroyChart('monthly');
  const ctx = document.getElementById('monthlyChart');
  charts.monthly = new Chart(ctx, {
    type: 'bar',
    data: {
      labels: stats.map(s => s.month),
      datasets: [
        {
          label: 'Total Aduan Masuk',
          data: stats.map(s => s.total),
          backgroundColor: 'rgba(148, 163, 184, 0.35)',
          borderColor: '#64748b',
          borderWidth: 1,
          borderRadius: 6,
        },
        {
          label: 'Selesai (Atasi Sendiri)',
          data: stats.map(s => s.self_handled),
          backgroundColor: '#14b8a6',
          borderRadius: 6,
        },
        {
          label: 'Selesai (Perlu Servis)',
          data: stats.map(s => s.need_service),
          backgroundColor: '#6366f1',
          borderRadius: 6,
        },
      ]
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      plugins: { legend: { position: 'bottom', labels: { boxWidth: 12, font: { family: 'Inter', size: 11 } } } },
      scales: {
        y: { beginAtZero: true, ticks: { stepSize: 1 } },
        x: { grid: { display: false } }
      }
    }
  });
}

function renderHandlingChart(items) {
  destroyChart('handling');
  const map = { atasi_sendiri: 0, perlu_servis: 0, belum_ditentukan: 0 };
  items.forEach(i => { map[i.label] = i.count; });

  const ctx = document.getElementById('handlingChart');
  charts.handling = new Chart(ctx, {
    type: 'doughnut',
    data: {
      labels: ['Atasi Sendiri', 'Perlu Servis', 'Belum Ditentukan'],
      datasets: [{
        data: [map.atasi_sendiri, map.perlu_servis, map.belum_ditentukan],
        backgroundColor: ['#14b8a6', '#f97316', '#cbd5e1'],
        borderWidth: 0,
      }]
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      cutout: '68%',
      plugins: { legend: { display: false } }
    }
  });

  document.getElementById('handlingLegend').innerHTML = `
    <div class="p-2 rounded-xl bg-teal-50"><div class="font-bold text-teal-700">${map.atasi_sendiri}</div><div class="text-[11px] text-teal-600">Atasi Sendiri</div></div>
    <div class="p-2 rounded-xl bg-orange-50"><div class="font-bold text-orange-700">${map.perlu_servis}</div><div class="text-[11px] text-orange-600">Perlu Servis</div></div>
    <div class="p-2 rounded-xl bg-slate-100"><div class="font-bold text-slate-700">${map.belum_ditentukan}</div><div class="text-[11px] text-slate-500">Belum Cek</div></div>
  `;
}

function renderTechnicianChart(stats) {
  destroyChart('tech');
  const ctx = document.getElementById('technicianChart');
  charts.tech = new Chart(ctx, {
    type: 'bar',
    data: {
      labels: stats.map(s => s.name),
      datasets: [
        {
          label: 'Pekerjaan Selesai',
          data: stats.map(s => s.completed),
          backgroundColor: '#10b981',
          borderRadius: 6,
        },
        {
          label: 'Sedang Berjalan',
          data: stats.map(s => s.in_progress),
          backgroundColor: '#f59e0b',
          borderRadius: 6,
        }
      ]
    },
    options: {
      indexAxis: 'y',
      responsive: true,
      maintainAspectRatio: false,
      plugins: { legend: { position: 'bottom', labels: { boxWidth: 12, font: { size: 11 } } } },
      scales: { x: { beginAtZero: true, ticks: { stepSize: 1 } }, y: { grid: { display: false } } }
    }
  });
}

function renderRoleChart(items) {
  destroyChart('role');
  const ctx = document.getElementById('roleChart');
  const labelMap = { mahasiswa: 'Mahasiswa', dosen: 'Dosen', tendik: 'Tendik', admin: 'Admin', teknisi: 'Teknisi', koordinator: 'Koordinator' };
  charts.role = new Chart(ctx, {
    type: 'doughnut',
    data: {
      labels: items.map(i => labelMap[i.label] || i.label),
      datasets: [{
        data: items.map(i => i.count),
        backgroundColor: ['#3b82f6', '#8b5cf6', '#10b981', '#f59e0b', '#ec4899'],
        borderWidth: 0,
      }]
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      cutout: '60%',
      plugins: { legend: { position: 'bottom', labels: { boxWidth: 10, font: { size: 11 } } } }
    }
  });
}

function renderTopRooms(rooms) {
  const max = Math.max(1, ...rooms.map(r => r.count));
  document.getElementById('topRoomsList').innerHTML = rooms.length ? rooms.map(r => `
    <div>
      <div class="flex justify-between text-xs mb-1">
        <span class="font-medium text-slate-700 truncate pr-2">${esc(r.label)}</span>
        <span class="font-bold text-slate-900">${r.count}</span>
      </div>
      <div class="h-2 bg-slate-100 rounded-full overflow-hidden">
        <div class="h-full bg-blue-600 rounded-full" style="width:${Math.round((r.count / max) * 100)}%"></div>
      </div>
    </div>
  `).join('') : '<div class="text-xs text-slate-400">Belum ada data.</div>';
}

// --- COMPLAINTS LIST (Hanya Aduan Aktif; yang Selesai pindah ke Log Aduan Selesai) ---
async function loadComplaints() {
  const params = new URLSearchParams();
  params.set('exclude_completed', '1');
  const q = document.getElementById('filterSearch').value;
  const st = document.getElementById('filterStatus').value;
  const hd = document.getElementById('filterHandling').value;
  const rl = document.getElementById('filterRole').value;
  if (q) params.set('q', q);
  if (st) params.set('status', st);
  if (hd) params.set('handling_type', hd);
  if (rl) params.set('reporter_role', rl);
  if (!isStaff()) params.set('all', '1');

  const res = await apiFetch('/api/complaints?' + params.toString());
  if (!res) return;
  const list = res.data || [];

  // Banner Alarm > 24 Jam di Daftar Aduan
  const overdueList = list.filter(c => c.is_overdue_24h);
  const lb = document.getElementById('listOverdueBanner');
  if (lb) {
    if (overdueList.length > 0) {
      document.getElementById('listOverdueText').textContent =
        `PERINGATAN ALARM >24 JAM: Terdapat ${overdueList.length} aduan belum ditangani & belum ada catatan teknisi (${overdueList.map(x => x.ticket_code).join(', ')}). Segera tugaskan teknisi & isi catatan!`;
      lb.classList.remove('hidden');
    } else {
      lb.classList.add('hidden');
    }
  }

  const tbody = document.getElementById('complaintsTableBody');
  tbody.innerHTML = list.length ? list.map(c => `
    <tr class="${c.is_overdue_24h ? 'alarm-row' : 'hover:bg-slate-50/80'} transition">
      <td class="px-5 py-3">
        <div class="flex flex-wrap items-center gap-1.5">
          <span class="text-xs font-bold text-blue-600">${esc(c.ticket_code)}</span>
          ${c.photo_url ? `<span class="text-[10px] px-1.5 py-0.5 rounded bg-sky-50 text-sky-700 font-semibold">📷 Foto</span>` : ''}
          ${c.needs_part_replacement === 'ya' ? `<span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-100 text-amber-800 font-semibold">🔧 Ganti Part</span>` : ''}
        </div>
        <div class="font-semibold text-slate-800">${esc(c.title)}</div>
        <div class="text-[11px] text-slate-500">${esc(c.category)} • ${fmtDate(c.created_at)}</div>
        ${c.is_overdue_24h ? `
          <div class="mt-1 inline-flex items-center gap-1.5 px-2 py-0.5 rounded-lg bg-rose-600 text-white text-[11px] font-bold alarm-badge">
            <span class="alarm-icon">🚨</span>
            <span>ALARM &gt;24 JAM (${Math.floor(c.hours_open)} jam) — Belum ditangani / tanpa catatan teknisi!</span>
          </div>
        ` : ''}
      </td>
      <td class="px-4 py-3">
        <div class="font-medium text-slate-800">${esc(c.reporter_name)}</div>
        <span class="text-[11px] px-2 py-0.5 rounded bg-slate-100 text-slate-600 capitalize">${esc(c.reporter_role)}</span>
      </td>
      <td class="px-4 py-3">
        <div class="font-medium text-slate-800">${esc(c.room_code)}</div>
        <div class="text-xs text-slate-500">${esc(c.room_name)}</div>
      </td>
      <td class="px-4 py-3">${badgePriority(c.priority)}</td>
      <td class="px-4 py-3">${badgeHandling(c.handling_type)}</td>
      <td class="px-4 py-3 text-xs text-slate-700">
        <div>${esc(c.service_technician_name || c.service_provider_name || c.assigned_name || '-')}</div>
        ${c.service_cost > 0 ? `<div class="text-[11px] text-slate-500">${fmtRupiah(c.service_cost)}</div>` : ''}
      </td>
      <td class="px-4 py-3">${badgeStatus(c.status)}</td>
      <td class="px-4 py-3 text-right">
        <button onclick="openComplaintDetail(${c.id})" class="px-3 py-1.5 rounded-lg ${c.is_overdue_24h ? 'bg-rose-600 hover:bg-rose-700 text-white' : 'bg-blue-50 hover:bg-blue-100 text-blue-700'} text-xs font-semibold">
          ${isStaff() ? 'Kelola' : 'Detail'}
        </button>
      </td>
    </tr>
  `).join('') : `<tr><td colspan="8" class="px-5 py-10 text-center text-slate-400">Tidak ada aduan aktif. Semua aduan selesai berada di menu <strong>Log Aduan Selesai</strong>.</td></tr>`;
}

// --- LOG ADUAN SELESAI ---
async function loadCompletedLogs() {
  const params = new URLSearchParams();
  params.set('status', 'selesai');
  const q = document.getElementById('completedSearch').value;
  if (q) params.set('q', q);
  if (!isStaff()) params.set('all', '1');

  const res = await apiFetch('/api/complaints?' + params.toString());
  if (!res) return;
  const list = res.data || [];
  const tbody = document.getElementById('completedTableBody');
  tbody.innerHTML = list.length ? list.map(c => `
    <tr class="hover:bg-emerald-50/40 transition">
      <td class="px-5 py-3">
        <div class="flex items-center gap-1.5">
          <span class="text-xs font-bold text-emerald-700">${esc(c.ticket_code)}</span>
          ${c.photo_url ? `<span class="text-[10px] px-1.5 py-0.5 rounded bg-sky-50 text-sky-700 font-semibold">📷 Foto</span>` : ''}
        </div>
        <div class="font-semibold text-slate-800">${esc(c.title)}</div>
        <div class="text-[11px] text-slate-400">${esc(c.category)} • Lapor: ${fmtDate(c.created_at)}</div>
      </td>
      <td class="px-4 py-3">
        <div class="font-medium text-slate-800">${esc(c.reporter_name)}</div>
        <span class="text-[11px] px-2 py-0.5 rounded bg-slate-100 text-slate-600 capitalize">${esc(c.reporter_role)}</span>
      </td>
      <td class="px-4 py-3">
        <div class="font-medium text-slate-800">${esc(c.room_code)}</div>
        <div class="text-xs text-slate-500">${esc(c.room_name)}</div>
      </td>
      <td class="px-4 py-3 space-y-1">
        <div>${badgeHandling(c.handling_type)}</div>
        <div class="text-[11px] text-slate-600">${c.needs_part_replacement === 'ya' ? '🔧 Part: ' + esc(c.part_replacement_notes) : 'Tanpa ganti part'}</div>
      </td>
      <td class="px-4 py-3 text-xs text-slate-700">
        <div>${esc(c.service_technician_name || c.service_provider_name || c.assigned_name || '-')}</div>
        ${c.service_cost > 0 ? `<div class="text-[11px] text-slate-500">${fmtRupiah(c.service_cost)}</div>` : ''}
      </td>
      <td class="px-4 py-3 text-xs font-semibold text-emerald-700">${fmtDate(c.resolved_at || c.updated_at)}</td>
      <td class="px-4 py-3 text-right">
        <button onclick="openComplaintDetail(${c.id})" class="px-3 py-1.5 rounded-lg bg-emerald-50 hover:bg-emerald-100 text-emerald-700 text-xs font-semibold">Detail</button>
      </td>
    </tr>
  `).join('') : `<tr><td colspan="7" class="px-5 py-10 text-center text-slate-400">Belum ada aduan yang selesai.</td></tr>`;
}

function exportCompletedCSV() {
  window.location.href = '/api/complaints/export/csv?status=selesai';
}

function resetFilters() {
  document.getElementById('filterSearch').value = '';
  document.getElementById('filterStatus').value = '';
  document.getElementById('filterHandling').value = '';
  document.getElementById('filterRole').value = '';
  loadComplaints();
}

function exportCSV() {
  const params = new URLSearchParams();
  if (document.getElementById('filterStatus').value) params.set('status', document.getElementById('filterStatus').value);
  if (document.getElementById('filterHandling').value) params.set('handling_type', document.getElementById('filterHandling').value);
  if (document.getElementById('filterRole').value) params.set('reporter_role', document.getElementById('filterRole').value);
  window.location.href = '/api/complaints/export/csv?' + params.toString();
}

async function openComplaintDetail(id) {
  const res = await apiFetch('/api/complaints/' + id);
  if (!res) return;
  const c = res.data;
  const logs = res.logs || [];

  document.getElementById('mTicket').textContent = c.ticket_code;
  document.getElementById('mTitle').textContent = c.title;
  document.getElementById('mReporter').textContent = `${c.reporter_name} (${c.reporter_role.toUpperCase()})`;
  document.getElementById('mRoom').textContent = `${c.room_code} - ${c.room_name} (${c.room_building})`;
  document.getElementById('mCategory').textContent = c.category;
  document.getElementById('mCreated').textContent = fmtDate(c.created_at);
  document.getElementById('mDesc').textContent = c.description;

  const photoWrap = document.getElementById('mPhotoWrap');
  if (c.photo_url) {
    document.getElementById('mPhotoImg').src = c.photo_url;
    document.getElementById('mPhotoLink').href = c.photo_url;
    photoWrap.classList.remove('hidden');
  } else {
    photoWrap.classList.add('hidden');
  }

  document.getElementById('mLogs').innerHTML = logs.length ? logs.map(l => `
    <div class="p-2.5 rounded-xl bg-slate-50 border border-slate-100 text-xs">
      <div class="flex justify-between font-semibold text-slate-800">
        <span>${esc(l.action)}</span>
        <span class="text-slate-400 font-normal">${fmtDate(l.created_at)}</span>
      </div>
      <div class="text-slate-600 mt-0.5">${esc(l.note || '-')}</div>
      <div class="text-[11px] text-slate-400 mt-0.5">Oleh: ${esc(l.actor_name)} (${esc(l.actor_role)})</div>
    </div>
  `).join('') : '<div class="text-xs text-slate-400">Belum ada riwayat.</div>';

  if (isStaff()) {
    document.getElementById('mStaffFormWrap').classList.remove('hidden');
    document.getElementById('mReadOnlyHandling').classList.add('hidden');

    document.getElementById('hComplaintId').value = c.id;
    document.getElementById('hStatus').value = c.status;
    document.getElementById('hPriority').value = c.priority;
    document.getElementById('hHandlingType').value = c.handling_type;
    document.getElementById('hNeedsPart').value = c.needs_part_replacement || '';
    document.getElementById('hPartNotes').value = c.part_replacement_notes || '';
    togglePartNotesInput();
    document.getElementById('hTechName').value = c.service_technician_name || '';
    document.getElementById('hCost').value = c.service_cost || 0;
    document.getElementById('hNotes').value = c.service_notes || '';

    document.getElementById('hAssignedTo').innerHTML = `<option value="">-- Belum Ditugaskan --</option>` +
      workersCache.map(w => `<option value="${w.id}" ${c.assigned_to === w.id ? 'selected' : ''}>${esc(w.name)} (${esc(w.role)})</option>`).join('');

    document.getElementById('hServiceProvider').innerHTML = `<option value="">-- Pilih Tenaga / Vendor --</option>` +
      providersCache.map(p => `<option value="${p.id}" data-name="${esc(p.name)}" ${c.service_provider_id === p.id ? 'selected' : ''}>[${p.type.toUpperCase()}] ${esc(p.name)}</option>`).join('');
  } else {
    document.getElementById('mStaffFormWrap').classList.add('hidden');
    document.getElementById('mReadOnlyHandling').classList.remove('hidden');
    document.getElementById('roStatus').innerHTML = badgeStatus(c.status);
    document.getElementById('roHandling').innerHTML = badgeHandling(c.handling_type);
    document.getElementById('roPart').textContent = c.needs_part_replacement === 'ya'
      ? `Ya (${c.part_replacement_notes || '-'})`
      : (c.needs_part_replacement === 'tidak' ? 'Tidak ada part diganti' : 'Belum dicek teknisi');
    document.getElementById('roAssigned').textContent = c.assigned_name || 'Belum ditugaskan';
    document.getElementById('roTech').textContent = c.service_technician_name || c.service_provider_name || '-';
    document.getElementById('roCost').textContent = fmtRupiah(c.service_cost);
    document.getElementById('roNotes').textContent = c.service_notes || 'Belum ada catatan penanganan.';
  }

  document.getElementById('complaintModal').classList.remove('hidden');
  lucide.createIcons();
}

function syncTechName() {
  const sel = document.getElementById('hServiceProvider');
  const opt = sel.options[sel.selectedIndex];
  const techInput = document.getElementById('hTechName');
  if (opt && opt.dataset.name && !techInput.value) {
    techInput.value = opt.dataset.name;
  }
}

function togglePartNotesInput() {
  const val = document.getElementById('hNeedsPart').value;
  document.getElementById('hPartNotesWrap').classList.toggle('hidden', val !== 'ya');
}

document.getElementById('handlingForm').addEventListener('submit', async (e) => {
  e.preventDefault();
  const id = document.getElementById('hComplaintId').value;
  const statusVal = document.getElementById('hStatus').value;
  const needsPart = document.getElementById('hNeedsPart').value;
  const partNotes = document.getElementById('hPartNotes').value.trim();
  const notes = document.getElementById('hNotes').value.trim();

  if (statusVal !== 'menunggu') {
    if (!needsPart) {
      toast('Wajib menandai terlebih dahulu apakah ada part yang perlu diganti (Ya / Tidak)!', 'error');
      document.getElementById('hNeedsPart').focus();
      return;
    }
    if (needsPart === 'ya' && !partNotes) {
      toast('Wajib mengisi rincian part yang perlu diganti!', 'error');
      document.getElementById('hPartNotes').focus();
      return;
    }
    if (!notes) {
      toast('Wajib mengisi catatan pengecekan / tindakan teknisi sebelum mengganti status!', 'error');
      document.getElementById('hNotes').focus();
      return;
    }
  }

  const assignedVal = document.getElementById('hAssignedTo').value;
  const spVal = document.getElementById('hServiceProvider').value;
  const payload = {
    status: statusVal,
    priority: document.getElementById('hPriority').value,
    handling_type: document.getElementById('hHandlingType').value,
    needs_part_replacement: needsPart,
    part_replacement_notes: partNotes,
    assigned_to: assignedVal ? Number(assignedVal) : null,
    service_provider_id: spVal ? Number(spVal) : null,
    service_technician_name: document.getElementById('hTechName').value,
    service_cost: Number(document.getElementById('hCost').value || 0),
    service_notes: notes,
  };
  await apiFetch(`/api/complaints/${id}/handling`, {
    method: 'PUT',
    body: JSON.stringify(payload),
  });
  toast(statusVal === 'selesai'
    ? 'Aduan ditandai SELESAI dan otomatis dipindahkan ke menu Log Aduan Selesai!'
    : 'Penanganan aduan berhasil disimpan');
  closeModal('complaintModal');
  loadDashboard();
  loadComplaints();
  loadCompletedLogs();
});

// --- CREATE COMPLAINT (dengan opsional Foto / Screenshot) ---
async function populateRoomSelect() {
  const sel = document.getElementById('cRoom');
  sel.innerHTML = roomsCache.map(r => `<option value="${r.id}">${esc(r.code)} - ${esc(r.name)} (${esc(r.building)})</option>`).join('');
  try {
    const res = await fetch('/api/public/next-ticket');
    const json = await res.json();
    if (json.next_ticket) {
      document.getElementById('cTicketPreview').value = json.next_ticket;
    }
  } catch (e) {}
}

function copyPortalTicketLink() {
  const val = document.getElementById('portalPopupLink').value;
  navigator.clipboard.writeText(val).then(() => toast('Link tiket berhasil disalin'));
}

function closePortalTicketPopup() {
  document.getElementById('portalTicketPopup').classList.add('hidden');
  navigate('complaints');
}

function previewPortalPhoto(input) {
  const file = input.files && input.files[0];
  if (!file) return;
  const reader = new FileReader();
  reader.onload = (e) => {
    document.getElementById('cPhotoPreviewImg').src = e.target.result;
    document.getElementById('cPhotoPlaceholder').classList.add('hidden');
    document.getElementById('cPhotoPreviewWrap').classList.remove('hidden');
  };
  reader.readAsDataURL(file);
}

function clearPortalPhoto(e) {
  e.preventDefault();
  e.stopPropagation();
  document.getElementById('cPhoto').value = '';
  document.getElementById('cPhotoPreviewImg').src = '';
  document.getElementById('cPhotoPlaceholder').classList.remove('hidden');
  document.getElementById('cPhotoPreviewWrap').classList.add('hidden');
}

document.getElementById('createComplaintForm').addEventListener('submit', async (e) => {
  e.preventDefault();
  const fd = new FormData();
  fd.append('title', document.getElementById('cTitle').value);
  fd.append('room_id', document.getElementById('cRoom').value);
  fd.append('category', document.getElementById('cCategory').value);
  fd.append('priority', document.getElementById('cPriority').value);
  fd.append('description', document.getElementById('cDesc').value);
  const photoFile = document.getElementById('cPhoto').files[0];
  if (photoFile) {
    fd.append('photo', photoFile);
  }
  const res = await fetch('/api/complaints', { method: 'POST', body: fd });
  const data = await res.json();
  if (!res.ok) {
    toast(data.error || 'Gagal mengirim aduan', 'error');
    return;
  }
  toast(data.message || 'Aduan berhasil dikirim');
  document.getElementById('createComplaintForm').reset();
  document.getElementById('cPhotoPlaceholder').classList.remove('hidden');
  document.getElementById('cPhotoPreviewWrap').classList.add('hidden');

  // Tampilkan Pop-up Informasi Bagian Umum & Perlengkapan UNEJ + Link Tiket
  const ticketCode = data.data && data.data.ticket_code ? data.data.ticket_code : '';
  const trackUrl = `${window.location.origin}/cek-tiket?kode=${encodeURIComponent(ticketCode)}`;
  document.getElementById('portalPopupCode').textContent = ticketCode;
  document.getElementById('portalPopupLink').value = trackUrl;
  document.getElementById('portalPopupTrackBtn').href = trackUrl;
  document.getElementById('portalTicketPopup').classList.remove('hidden');
  lucide.createIcons();
});

// --- QR CODE FORM PUBLIK ---
function initQRCodeView() {
  const baseInput = document.getElementById('qrBaseUrl');
  if (!baseInput.value) {
    baseInput.value = window.location.origin;
  }
  const roomSel = document.getElementById('qrRoomSelect');
  roomSel.innerHTML = `<option value="">Semua Ruangan (Form Umum)</option>` +
    roomsCache.map(r => `<option value="${esc(r.code)}">${esc(r.code)} - ${esc(r.name)} (${esc(r.building)})</option>`).join('');
  generateQRCode();
  lucide.createIcons();
}

function generateQRCode() {
  const base = (document.getElementById('qrBaseUrl').value || window.location.origin).replace(/\/+$/, '');
  const roomSel = document.getElementById('qrRoomSelect');
  const roomCode = roomSel ? roomSel.value : '';
  const url = roomCode ? `${base}/lapor?room=${encodeURIComponent(roomCode)}` : `${base}/lapor`;

  document.getElementById('qrFullUrl').value = url;
  document.getElementById('qrOpenLink').href = url;

  const opt = roomSel && roomSel.options[roomSel.selectedIndex];
  document.getElementById('qrRoomLabel').textContent = roomCode && opt ? opt.textContent : 'Semua Ruangan Kampus';

  const box = document.getElementById('qrCanvasBox');
  box.innerHTML = '';
  if (typeof QRCode !== 'undefined') {
    new QRCode(box, {
      text: url,
      width: 200,
      height: 200,
      colorDark: '#0f172a',
      colorLight: '#ffffff',
      correctLevel: QRCode.CorrectLevel.H,
    });
  }
}

function copyQRLink() {
  const val = document.getElementById('qrFullUrl').value;
  navigator.clipboard.writeText(val).then(() => toast('Link formulir publik berhasil disalin'));
}

function downloadQRCode() {
  const canvas = document.querySelector('#qrCanvasBox canvas');
  const img = document.querySelector('#qrCanvasBox img');
  const dataUrl = canvas ? canvas.toDataURL('image/png') : (img ? img.src : '');
  if (!dataUrl) return;
  const a = document.createElement('a');
  a.href = dataUrl;
  const code = document.getElementById('qrRoomSelect').value || 'umum';
  a.download = `qr-aduan-${code}.png`;
  a.click();
}

function printQRPoster() {
  const poster = document.getElementById('qrPosterCard').outerHTML;
  const url = document.getElementById('qrFullUrl').value;
  const w = window.open('', '_blank', 'width=520,height=680');
  w.document.write(`
    <!DOCTYPE html><html><head><title>Cetak QR AduanFP</title>
    <script src="https://cdn.tailwindcss.com"><\/script></head>
    <body class="p-8 flex flex-col items-center justify-center min-h-screen bg-white">
      <div class="w-80">${poster}</div>
      <div class="mt-4 text-xs text-slate-600 font-mono break-all text-center">${url}</div>
      <script>setTimeout(() => window.print(), 500);<\/script>
    </body></html>
  `);
  w.document.close();
}

// --- LIVE SSE NOTIFICATIONS (ADMIN / KOORDINATOR / TEKNISI) ---
function playNotifSound() {
  if (!notifSoundEnabled) return;
  try {
    const AudioCtx = window.AudioContext || window.webkitAudioContext;
    const ctx = new AudioCtx();
    const osc = ctx.createOscillator();
    const gain = ctx.createGain();
    osc.type = 'sine';
    osc.frequency.setValueAtTime(880, ctx.currentTime);
    osc.frequency.exponentialRampToValueAtTime(1174.66, ctx.currentTime + 0.14);
    gain.gain.setValueAtTime(0.08, ctx.currentTime);
    gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + 0.35);
    osc.connect(gain);
    gain.connect(ctx.destination);
    osc.start();
    osc.stop(ctx.currentTime + 0.36);
  } catch (e) {}
}

function toggleNotifSound() {
  notifSoundEnabled = !notifSoundEnabled;
  document.getElementById('btnSoundToggle').textContent = notifSoundEnabled ? '🔊' : '🔇';
  toast(notifSoundEnabled ? 'Suara notifikasi aktif' : 'Suara notifikasi dimatikan');
}

function toggleNotifDropdown() {
  const dd = document.getElementById('notifDropdown');
  dd.classList.toggle('hidden');
  if (!dd.classList.contains('hidden')) {
    markAllNotifRead();
  }
}

function markAllNotifRead() {
  unreadNotifCount = 0;
  updateNotifBadge();
}

function updateNotifBadge() {
  const badge = document.getElementById('notifBadge');
  if (!badge) return;
  if (unreadNotifCount > 0) {
    badge.textContent = unreadNotifCount > 99 ? '99+' : String(unreadNotifCount);
    badge.classList.remove('hidden');
  } else {
    badge.classList.add('hidden');
  }
}

function renderNotifList() {
  const listEl = document.getElementById('notifList');
  if (!listEl) return;
  if (!liveNotifications.length) {
    listEl.innerHTML = `<div class="p-6 text-center text-xs text-slate-400">Belum ada notifikasi aduan baru sesi ini.</div>`;
    return;
  }
  listEl.innerHTML = liveNotifications.map(n => `
    <div onclick="openFromNotif(${n.id})" class="p-3.5 hover:bg-blue-50/60 cursor-pointer flex gap-3 transition">
      ${n.photo_url
        ? `<img src="${esc(n.photo_url)}" class="w-11 h-11 rounded-xl object-cover border border-slate-200 shrink-0" />`
        : `<div class="w-11 h-11 rounded-xl bg-blue-100 text-blue-700 flex items-center justify-center font-bold text-xs shrink-0">${esc((n.reporter_role || 'P').slice(0,3).toUpperCase())}</div>`
      }
      <div class="min-w-0 flex-1">
        <div class="flex items-center justify-between gap-2">
          <span class="text-[11px] font-bold text-blue-600">${esc(n.ticket_code)}</span>
          <span class="text-[10px] px-1.5 py-0.5 rounded bg-slate-100 text-slate-600 capitalize">${esc(n.source === 'public' ? 'QR Publik' : 'Portal')}</span>
        </div>
        <div class="text-xs font-semibold text-slate-900 truncate mt-0.5">${esc(n.title)}</div>
        <div class="text-[11px] text-slate-500 truncate">${esc(n.reporter_name)} (${esc(n.reporter_role)}) • ${esc(n.room_name)}</div>
      </div>
    </div>
  `).join('');
}

function openFromNotif(id) {
  document.getElementById('notifDropdown').classList.add('hidden');
  openComplaintDetail(id);
}

async function connectLiveNotifications() {
  if (!isStaff()) return;
  document.getElementById('liveNotifWrap').classList.remove('hidden');

  try {
    const recent = await apiFetch('/api/notifications/recent');
    if (recent && recent.data) {
      liveNotifications = recent.data;
      renderNotifList();
    }
  } catch (e) {}

  if (notifEventSource) notifEventSource.close();
  notifEventSource = new EventSource('/api/notifications/stream');

  notifEventSource.addEventListener('new_complaint', (e) => {
    try {
      const ev = JSON.parse(e.data);
      liveNotifications.unshift(ev);
      if (liveNotifications.length > 25) liveNotifications.pop();
      unreadNotifCount += 1;
      updateNotifBadge();
      renderNotifList();
      playNotifSound();

      // Tampilkan Live Banner di Dashboard
      const banner = document.getElementById('liveBanner');
      if (banner) {
        document.getElementById('liveBannerText').textContent =
          `[${ev.ticket_code}] ${ev.title} — ${ev.reporter_name} (${ev.reporter_role}) di ${ev.room_name}`;
        document.getElementById('liveBannerBtn').onclick = () => openComplaintDetail(ev.id);
        banner.classList.remove('hidden');
      }

      toast(`🔔 Aduan baru masuk: ${ev.ticket_code} - ${ev.title}`);

      // Auto-refresh Dashboard & Daftar Aduan secara live
      if (!document.getElementById('view-dashboard').classList.contains('hidden')) {
        loadDashboard();
      }
      if (!document.getElementById('view-complaints').classList.contains('hidden')) {
        loadComplaints();
      }
    } catch (err) {}
  });
}

// --- MASTER ROOMS ---
async function loadRoomsTable() {
  const res = await apiFetch('/api/rooms');
  if (!res) return;
  roomsCache = res.data || [];
  document.getElementById('roomsTableBody').innerHTML = roomsCache.map(r => `
    <tr>
      <td class="px-5 py-3 font-bold text-blue-700">${esc(r.code)}</td>
      <td class="px-4 py-3 font-medium text-slate-800">${esc(r.name)}</td>
      <td class="px-4 py-3 text-slate-600">${esc(r.building)} • ${esc(r.floor)}</td>
      <td class="px-4 py-3 text-slate-600">${esc(r.category)}</td>
      <td class="px-4 py-3 text-slate-600">${r.capacity} orang</td>
      <td class="px-4 py-3"><span class="px-2.5 py-0.5 rounded-full text-xs font-semibold ${r.status === 'aktif' ? 'bg-emerald-50 text-emerald-700' : 'bg-amber-50 text-amber-700'} capitalize">${esc(r.status)}</span></td>
      <td class="px-4 py-3 text-right">
        <button onclick="deleteRoom(${r.id})" class="text-xs font-semibold text-rose-600 hover:underline">Hapus</button>
      </td>
    </tr>
  `).join('');
}

function openRoomModal() { document.getElementById('roomModal').classList.remove('hidden'); }
document.getElementById('roomForm').addEventListener('submit', async (e) => {
  e.preventDefault();
  await apiFetch('/api/rooms', {
    method: 'POST',
    body: JSON.stringify({
      code: document.getElementById('rmCode').value,
      name: document.getElementById('rmName').value,
      building: document.getElementById('rmBuilding').value,
      floor: document.getElementById('rmFloor').value,
      category: document.getElementById('rmCat').value,
      capacity: Number(document.getElementById('rmCap').value || 0),
      status: 'aktif',
    })
  });
  toast('Ruangan berhasil ditambahkan');
  document.getElementById('roomForm').reset();
  closeModal('roomModal');
  loadRoomsTable();
});
async function deleteRoom(id) {
  if (!confirm('Hapus ruangan ini?')) return;
  await apiFetch('/api/rooms/' + id, { method: 'DELETE' });
  toast('Ruangan dihapus');
  loadRoomsTable();
}

// --- MASTER SERVICE PROVIDERS ---
async function loadProvidersTable() {
  const res = await apiFetch('/api/service-providers');
  if (!res) return;
  providersCache = res.data || [];
  document.getElementById('providersTableBody').innerHTML = providersCache.map(p => `
    <tr>
      <td class="px-5 py-3 font-semibold text-slate-800">${esc(p.name)}</td>
      <td class="px-4 py-3"><span class="px-2.5 py-0.5 rounded-full text-xs font-semibold ${p.type === 'internal' ? 'bg-teal-50 text-teal-700' : 'bg-orange-50 text-orange-700'} capitalize">${esc(p.type)}</span></td>
      <td class="px-4 py-3 text-slate-700">${esc(p.specialty)}</td>
      <td class="px-4 py-3 text-slate-600">${esc(p.company || '-')}</td>
      <td class="px-4 py-3 text-xs text-slate-600"><div>${esc(p.phone || '-')}</div><div class="text-slate-400">${esc(p.email || '')}</div></td>
      <td class="px-4 py-3 text-right">
        <button onclick="deleteProvider(${p.id})" class="text-xs font-semibold text-rose-600 hover:underline">Hapus</button>
      </td>
    </tr>
  `).join('');
}

function openProviderModal() { document.getElementById('providerModal').classList.remove('hidden'); }
document.getElementById('providerForm').addEventListener('submit', async (e) => {
  e.preventDefault();
  await apiFetch('/api/service-providers', {
    method: 'POST',
    body: JSON.stringify({
      name: document.getElementById('spName').value,
      type: document.getElementById('spType').value,
      specialty: document.getElementById('spSpec').value,
      company: document.getElementById('spCompany').value,
      phone: document.getElementById('spPhone').value,
      email: document.getElementById('spEmail').value,
    })
  });
  toast('Tenaga servis ditambahkan');
  document.getElementById('providerForm').reset();
  closeModal('providerModal');
  loadProvidersTable();
});
async function deleteProvider(id) {
  if (!confirm('Hapus tenaga servis ini?')) return;
  await apiFetch('/api/service-providers/' + id, { method: 'DELETE' });
  toast('Tenaga servis dihapus');
  loadProvidersTable();
}

// --- MASTER USERS & EMPLOYMENT STATUSES ---
function formatWaLink(num) {
  const digits = String(num || '').replace(/\D/g, '');
  if (!digits) return '';
  if (digits.startsWith('0')) return 'https://wa.me/62' + digits.slice(1);
  if (digits.startsWith('62')) return 'https://wa.me/' + digits;
  return 'https://wa.me/62' + digits;
}

async function loadEmpStatuses() {
  const res = await apiFetch('/api/employment-statuses');
  if (!res) return;
  empStatusesCache = res.data || [];
  const sel = document.getElementById('uEmpStatus');
  if (sel) {
    const prev = sel.value;
    sel.innerHTML = `<option value="">-- Pilih Status --</option>` +
      empStatusesCache.map(s => `<option value="${esc(s.name)}">${esc(s.name)}</option>`).join('');
    if (prev) sel.value = prev;
  }
  const listEl = document.getElementById('statusCatList');
  if (listEl) {
    listEl.innerHTML = empStatusesCache.length ? empStatusesCache.map(s => `
      <div class="px-3.5 py-2.5 flex items-center justify-between text-sm">
        <span class="font-semibold text-slate-800">${esc(s.name)}</span>
        <button type="button" onclick="deleteStatusCat(${s.id})" class="text-xs font-semibold text-rose-600 hover:underline">Hapus</button>
      </div>
    `).join('') : '<div class="p-4 text-center text-xs text-slate-400">Belum ada kategori status.</div>';
  }
}

async function loadUsersTable() {
  await loadEmpStatuses();
  const res = await apiFetch('/api/users');
  if (!res) return;
  usersCache = res.data || [];
  document.getElementById('usersTableBody').innerHTML = usersCache.map(u => {
    const waNum = u.whatsapp || u.phone || '';
    const waLink = formatWaLink(waNum);
    return `
      <tr class="hover:bg-slate-50/70 transition">
        <td class="px-5 py-3">
          <div class="flex items-center gap-3">
            ${u.photo_url
              ? `<a href="${esc(u.photo_url)}" target="_blank"><img src="${esc(u.photo_url)}" alt="${esc(u.name)}" class="w-10 h-10 rounded-full object-cover border border-slate-200 shrink-0" /></a>`
              : `<div class="w-10 h-10 rounded-full bg-blue-100 text-blue-700 font-heading font-bold text-sm flex items-center justify-center shrink-0">${esc((u.name || 'U').charAt(0).toUpperCase())}</div>`
            }
            <div>
              <div class="font-semibold text-slate-800">${esc(u.name)}</div>
              <div class="text-xs text-slate-500">${esc(u.email)}</div>
            </div>
          </div>
        </td>
        <td class="px-4 py-3 space-y-1">
          <div><span class="px-2.5 py-0.5 rounded-full text-xs font-semibold bg-blue-50 text-blue-700 capitalize">${esc(u.role)}</span></div>
          ${u.employment_status ? `<div><span class="px-2 py-0.5 rounded-md text-[11px] font-bold bg-amber-50 text-amber-800 border border-amber-200">${esc(u.employment_status)}</span></div>` : ''}
        </td>
        <td class="px-4 py-3 text-xs">
          <div class="font-medium text-slate-700">${esc(u.nim_nip || '-')}</div>
          <div class="text-slate-500">${esc(u.unit_kerja || '-')}</div>
        </td>
        <td class="px-4 py-3 text-xs">
          ${waNum
            ? `<a href="${waLink}" target="_blank" class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-emerald-50 hover:bg-emerald-100 text-emerald-700 font-semibold border border-emerald-200">💬 ${esc(waNum)}</a>`
            : `<span class="text-slate-400">-</span>`
          }
        </td>
        <td class="px-4 py-3 text-slate-600 text-xs">${esc(u.specialty || '-')}</td>
        <td class="px-4 py-3 text-right whitespace-nowrap space-x-1.5">
          <button onclick="openEditUserModal(${u.id})" class="px-2.5 py-1 rounded-lg bg-blue-50 hover:bg-blue-100 text-blue-700 text-xs font-semibold">Edit</button>
          <button onclick="deleteUser(${u.id}, '${esc(u.name)}')" class="px-2.5 py-1 rounded-lg bg-rose-50 hover:bg-rose-100 text-rose-700 text-xs font-semibold">Hapus</button>
        </td>
      </tr>
    `;
  }).join('');
}

function previewUserPhoto(input) {
  const file = input.files && input.files[0];
  if (!file) return;
  const reader = new FileReader();
  reader.onload = (e) => {
    document.getElementById('uPhotoImg').src = e.target.result;
    document.getElementById('uPhotoImg').classList.remove('hidden');
    document.getElementById('uPhotoInitial').classList.add('hidden');
  };
  reader.readAsDataURL(file);
}

async function openUserModal() {
  await loadEmpStatuses();
  document.getElementById('userForm').reset();
  document.getElementById('uId').value = '';
  document.getElementById('userModalTitle').textContent = 'Tambah Pengguna Baru';
  document.getElementById('uPass').required = true;
  document.getElementById('uPass').value = 'password123';
  document.getElementById('uPassHint').textContent = '*';
  document.getElementById('uSubmitBtn').textContent = 'Simpan Pengguna';
  document.getElementById('uPhotoImg').classList.add('hidden');
  document.getElementById('uPhotoInitial').classList.remove('hidden');
  document.getElementById('uPhotoInitial').textContent = 'U';
  document.getElementById('userModal').classList.remove('hidden');
}

async function openEditUserModal(id) {
  await loadEmpStatuses();
  const u = usersCache.find(x => x.id === id);
  if (!u) return;
  document.getElementById('userForm').reset();
  document.getElementById('uId').value = u.id;
  document.getElementById('userModalTitle').textContent = 'Edit Pengguna: ' + u.name;
  document.getElementById('uName').value = u.name || '';
  document.getElementById('uEmail').value = u.email || '';
  document.getElementById('uPass').required = false;
  document.getElementById('uPass').value = '';
  document.getElementById('uPassHint').textContent = '(kosongkan jika tidak ganti)';
  document.getElementById('uRole').value = u.role || 'mahasiswa';
  document.getElementById('uEmpStatus').value = u.employment_status || '';
  document.getElementById('uWhatsApp').value = u.whatsapp || u.phone || '';
  document.getElementById('uNim').value = u.nim_nip || '';
  document.getElementById('uUnit').value = u.unit_kerja || '';
  document.getElementById('uSpec').value = u.specialty || '';
  document.getElementById('uSubmitBtn').textContent = 'Simpan Perubahan';

  if (u.photo_url) {
    document.getElementById('uPhotoImg').src = u.photo_url;
    document.getElementById('uPhotoImg').classList.remove('hidden');
    document.getElementById('uPhotoInitial').classList.add('hidden');
  } else {
    document.getElementById('uPhotoImg').classList.add('hidden');
    document.getElementById('uPhotoInitial').classList.remove('hidden');
    document.getElementById('uPhotoInitial').textContent = (u.name || 'U').charAt(0).toUpperCase();
  }
  document.getElementById('userModal').classList.remove('hidden');
}

async function quickAddEmpStatus() {
  const name = prompt('Masukkan nama kategori status baru (contoh: CS, P3K, PPPK, Kontrak, dll.):');
  if (!name || !name.trim()) return;
  await apiFetch('/api/employment-statuses', {
    method: 'POST',
    body: JSON.stringify({ name: name.trim() }),
  });
  await loadEmpStatuses();
  document.getElementById('uEmpStatus').value = name.trim();
  toast(`Kategori status "${name.trim()}" ditambahkan`);
}

async function openStatusCatModal() {
  await loadEmpStatuses();
  document.getElementById('statusCatModal').classList.remove('hidden');
}

document.getElementById('statusCatForm').addEventListener('submit', async (e) => {
  e.preventDefault();
  const input = document.getElementById('newStatusCatName');
  const name = input.value.trim();
  if (!name) return;
  await apiFetch('/api/employment-statuses', {
    method: 'POST',
    body: JSON.stringify({ name }),
  });
  input.value = '';
  toast(`Kategori status "${name}" berhasil ditambahkan`);
  await loadEmpStatuses();
});

async function deleteStatusCat(id) {
  if (!confirm('Hapus kategori status ini?')) return;
  await apiFetch('/api/employment-statuses/' + id, { method: 'DELETE' });
  toast('Kategori status dihapus');
  await loadEmpStatuses();
}

document.getElementById('userForm').addEventListener('submit', async (e) => {
  e.preventDefault();
  const id = document.getElementById('uId').value;
  const fd = new FormData();
  fd.append('name', document.getElementById('uName').value);
  fd.append('email', document.getElementById('uEmail').value);
  const pass = document.getElementById('uPass').value;
  if (pass) fd.append('password', pass);
  fd.append('role', document.getElementById('uRole').value);
  fd.append('employment_status', document.getElementById('uEmpStatus').value);
  fd.append('whatsapp', document.getElementById('uWhatsApp').value);
  fd.append('phone', document.getElementById('uWhatsApp').value);
  fd.append('nim_nip', document.getElementById('uNim').value);
  fd.append('unit_kerja', document.getElementById('uUnit').value);
  fd.append('specialty', document.getElementById('uSpec').value);
  const photo = document.getElementById('uPhoto').files[0];
  if (photo) fd.append('photo', photo);

  const url = id ? `/api/users/${id}` : '/api/users';
  const method = id ? 'PUT' : 'POST';
  const res = await fetch(url, { method, body: fd });
  const data = await res.json();
  if (!res.ok) {
    toast(data.error || 'Gagal menyimpan pengguna', 'error');
    return;
  }
  toast(data.message || 'Data pengguna tersimpan');
  document.getElementById('userForm').reset();
  closeModal('userModal');
  loadUsersTable();
});

async function deleteUser(id, name) {
  if (!confirm(`Yakin ingin menghapus pengguna "${name}"?`)) return;
  await apiFetch('/api/users/' + id, { method: 'DELETE' });
  toast('Pengguna berhasil dihapus');
  loadUsersTable();
}

function closeModal(id) {
  document.getElementById(id).classList.add('hidden');
}

// --- INIT ---
async function init() {
  const me = await apiFetch('/api/auth/me');
  if (!me) return;
  currentUser = me.user;

  document.getElementById('sidebarUserName').textContent = currentUser.name;
  document.getElementById('sidebarUserRole').textContent = currentUser.role;
  document.getElementById('roleBadge').textContent = currentUser.role;
  document.getElementById('userAvatar').textContent = (currentUser.name || 'U').charAt(0).toUpperCase();

  if (isAdmin()) {
    document.getElementById('masterNavGroup').classList.remove('hidden');
  }
  if (isStaff()) {
    document.getElementById('btnExportCSV').classList.remove('hidden');
    const expComp = document.getElementById('btnExportCompletedCSV');
    if (expComp) expComp.classList.remove('hidden');
  }

  // Preload master caches
  const [rRes, spRes, wRes] = await Promise.all([
    apiFetch('/api/rooms'),
    apiFetch('/api/service-providers'),
    apiFetch('/api/workers'),
  ]);
  roomsCache = (rRes && rRes.data) || [];
  providersCache = (spRes && spRes.data) || [];
  workersCache = (wRes && wRes.data) || [];

  lucide.createIcons();
  connectLiveNotifications();
  navigate('dashboard');
}

init();
