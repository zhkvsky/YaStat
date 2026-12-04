// Application state for filters, pagination, color theme, and chart instances
const state = {
    theme: localStorage.getItem('yastat-theme') === 'dark' ? 'dark' : 'light',
    from: '',
    to: '',
    usersSearch: '',
    usersLimit: 15,
    usersOffset: 0,
    usersTotal: 0,
    auditUserID: '',
    auditEventType: '',
    auditLimit: 20,
    auditOffset: 0,
    auditTotal: 0,
    selectedModalUserID: '',
    lastKPI: null,
    lastDailyPoints: [],
    lastModalStats: [],
    dailyChart: null,
    donutChart: null,
    modalChart: null
};

// Distinct service colors: Mail (Orange), Disk (Blue), Messenger (Emerald), Telemost (Violet)
const serviceColors = {
    mail: '#ea580c',
    disk: '#2563eb',
    messenger: '#10b981',
    telemost: '#8b5cf6'
};

const numFmt = new Intl.NumberFormat('ru-RU');

document.addEventListener('DOMContentLoaded', async () => {
    syncThemeUI();
    bindEvents();
    await loadOverviewData(true);
});

function isDarkTheme() {
    return state.theme === 'dark';
}

function syncThemeUI() {
    const html = document.documentElement;
    const toggleBtn = document.getElementById('theme-toggle');
    const sunIcon = document.getElementById('theme-icon-sun');
    const moonIcon = document.getElementById('theme-icon-moon');
    const dark = isDarkTheme();

    if (dark) {
        html.classList.add('dark');
        toggleBtn.setAttribute('aria-checked', 'true');
        sunIcon.classList.add('hidden');
        moonIcon.classList.remove('hidden');
    } else {
        html.classList.remove('dark');
        toggleBtn.setAttribute('aria-checked', 'false');
        moonIcon.classList.add('hidden');
        sunIcon.classList.remove('hidden');
    }
}

function toggleTheme() {
    state.theme = isDarkTheme() ? 'light' : 'dark';
    localStorage.setItem('yastat-theme', state.theme);
    syncThemeUI();

    if (state.lastDailyPoints.length > 0) {
        renderDailyAreaChart(state.lastDailyPoints);
    }
    if (state.lastKPI) {
        renderDonutChart(state.lastKPI);
    }
    if (!document.getElementById('user-modal').classList.contains('hidden') && state.lastModalStats.length > 0) {
        renderUserModalStats(state.lastModalStats);
    }
}

function bindEvents() {
    document.getElementById('theme-toggle').addEventListener('click', toggleTheme);

    document.getElementById('btn-apply-dates').addEventListener('click', () => {
        state.from = document.getElementById('filter-from').value;
        state.to = document.getElementById('filter-to').value;
        state.usersOffset = 0;
        state.auditOffset = 0;
        refreshActiveTab();
    });

    document.getElementById('btn-reset-dates').addEventListener('click', async () => {
        state.from = '';
        state.to = '';
        state.usersOffset = 0;
        state.auditOffset = 0;
        await loadOverviewData(true);
        if (!document.getElementById('view-audit').classList.contains('hidden')) {
            await loadAuditLogs();
        }
    });

    document.getElementById('tab-overview').addEventListener('click', () => switchTab('overview'));
    document.getElementById('tab-audit').addEventListener('click', () => switchTab('audit'));

    // Debounced employee search input
    let searchTimer = null;
    document.getElementById('users-search').addEventListener('input', (e) => {
        clearTimeout(searchTimer);
        searchTimer = setTimeout(() => {
            state.usersSearch = e.target.value.trim();
            state.usersOffset = 0;
            loadUsers();
        }, 300);
    });

    // Event delegation for employee table rows
    document.getElementById('users-tbody').addEventListener('click', (e) => {
        const row = e.target.closest('tr[data-user-id]');
        if (row && row.dataset.userId) {
            openUserModal(row.dataset.userId);
        }
    });

    document.getElementById('users-prev').addEventListener('click', () => {
        if (state.usersOffset >= state.usersLimit) {
            state.usersOffset -= state.usersLimit;
            loadUsers();
        }
    });

    document.getElementById('users-next').addEventListener('click', () => {
        if (state.usersOffset + state.usersLimit < state.usersTotal) {
            state.usersOffset += state.usersLimit;
            loadUsers();
        }
    });

    document.getElementById('btn-audit-search').addEventListener('click', () => {
        state.auditUserID = document.getElementById('audit-user-filter').value.trim();
        state.auditEventType = document.getElementById('audit-event-filter').value.trim();
        state.auditOffset = 0;
        loadAuditLogs();
    });

    document.getElementById('audit-prev').addEventListener('click', () => {
        if (state.auditOffset >= state.auditLimit) {
            state.auditOffset -= state.auditLimit;
            loadAuditLogs();
        }
    });

    document.getElementById('audit-next').addEventListener('click', () => {
        if (state.auditOffset + state.auditLimit < state.auditTotal) {
            state.auditOffset += state.auditLimit;
            loadAuditLogs();
        }
    });

    document.getElementById('modal-close').addEventListener('click', closeUserModal);
    document.getElementById('user-modal').addEventListener('click', (e) => {
        if (e.target.id === 'user-modal') {
            closeUserModal();
        }
    });

    document.getElementById('modal-open-audit').addEventListener('click', () => {
        const uid = state.selectedModalUserID;
        closeUserModal();
        document.getElementById('audit-user-filter').value = uid;
        state.auditUserID = uid;
        state.auditOffset = 0;
        switchTab('audit');
    });
}

function switchTab(tabName) {
    const isOverview = tabName === 'overview';
    const tabOverview = document.getElementById('tab-overview');
    const tabAudit = document.getElementById('tab-audit');
    const viewOverview = document.getElementById('view-overview');
    const viewAudit = document.getElementById('view-audit');

    const activeClass = 'py-2.5 text-sm font-medium border-b-2 border-blue-600 text-blue-600 dark:border-blue-500 dark:text-blue-400 transition cursor-pointer';
    const inactiveClass = 'py-2.5 text-sm font-medium border-b-2 border-transparent text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200 transition cursor-pointer';

    if (isOverview) {
        tabOverview.className = activeClass;
        tabAudit.className = inactiveClass;
        viewOverview.classList.remove('hidden');
        viewAudit.classList.add('hidden');
        loadOverviewData(false);
    } else {
        tabAudit.className = activeClass;
        tabOverview.className = inactiveClass;
        viewAudit.classList.remove('hidden');
        viewOverview.classList.add('hidden');
        loadAuditLogs();
    }
}

function refreshActiveTab() {
    if (!document.getElementById('view-overview').classList.contains('hidden')) {
        loadOverviewData(false);
    } else {
        loadAuditLogs();
    }
}

function buildDateParams() {
    const params = new URLSearchParams();
    if (state.from) params.set('from', state.from);
    if (state.to) params.set('to', state.to);
    return params;
}

async function loadOverviewData(syncDateInputs) {
    await loadKPI(syncDateInputs);
    await Promise.all([loadDailyCharts(), loadUsers()]);
}

async function loadKPI(syncDateInputs) {
    try {
        const params = buildDateParams();
        const res = await fetch(`/api/kpi?${params.toString()}`);
        const data = await res.json();
        state.lastKPI = data;

        if (syncDateInputs && data.min_date && data.max_date) {
            state.from = data.min_date;
            state.to = data.max_date;
            document.getElementById('filter-from').value = data.min_date;
            document.getElementById('filter-to').value = data.max_date;
        }

        const totalUsers = data.total_users || 0;
        const activeUsers = data.active_users || 0;
        const activePct = totalUsers > 0 ? Math.round((activeUsers / totalUsers) * 100) : 0;

        document.getElementById('kpi-active-users').textContent = numFmt.format(activeUsers);
        document.getElementById('kpi-total-users').textContent = `из ${numFmt.format(totalUsers)}`;
        document.getElementById('kpi-users-pct').textContent = `Вовлечённость: ${activePct}%`;

        document.getElementById('kpi-mail-sent').textContent = numFmt.format(data.mail_sent || 0);
        document.getElementById('kpi-mail-details').textContent =
            `Получ.: ${numFmt.format(data.mail_received || 0)} • Прочит.: ${numFmt.format(data.mail_read || 0)} • Отв.: ${numFmt.format(data.mail_replied || 0)}`;

        document.getElementById('kpi-disk-uploaded').textContent = numFmt.format(data.disk_uploaded || 0);
        document.getElementById('kpi-disk-details').textContent =
            `Скач.: ${numFmt.format(data.disk_downloaded || 0)} • Просм.: ${numFmt.format(data.disk_views || 0)}`;

        document.getElementById('kpi-messenger-calls').textContent = numFmt.format(data.messenger_calls || 0);
        document.getElementById('kpi-messenger-details').textContent =
            `Чатов: ${numFmt.format(data.messenger_chats || 0)} • Каналов: ${numFmt.format(data.messenger_channels || 0)}`;

        document.getElementById('kpi-telemost-minutes').textContent = numFmt.format(data.telemost_minutes || 0);
        document.getElementById('kpi-telemost-details').textContent =
            `Встреч: ${numFmt.format(data.telemost_conferences || 0)} (созд.: ${numFmt.format(data.telemost_created || 0)}) • Ср.: ${data.telemost_avg_minutes || 0}м • Эфиров: ${numFmt.format(data.telemost_streams || 0)}`;

        renderDonutChart(data);
    } catch (err) {
        console.error('Failed to load KPI summary:', err);
    }
}

async function loadDailyCharts() {
    try {
        const params = buildDateParams();
        const res = await fetch(`/api/charts/daily?${params.toString()}`);
        const points = await res.json();
        state.lastDailyPoints = points;
        renderDailyAreaChart(points);
    } catch (err) {
        console.error('Failed to load daily charts:', err);
    }
}

function renderDailyAreaChart(points) {
    const dark = isDarkTheme();
    const labelColor = dark ? '#94a3b8' : '#64748b';
    const legendColor = dark ? '#cbd5e1' : '#334155';
    const gridColor = dark ? '#1e293b' : '#e2e8f0';

    const categories = points.map(p => p.date);
    const mailSeries = points.map(p => p.mail_sent + p.mail_read);
    const diskSeries = points.map(p => p.disk_uploaded + p.disk_downloaded + p.disk_views);
    const messengerSeries = points.map(p => p.messenger_calls + p.messenger_chats);
    const telemostSeries = points.map(p => p.telemost_conferences);

    const options = {
        chart: {
            type: 'area',
            height: 300,
            background: 'transparent',
            toolbar: { show: false },
            zoom: { enabled: false }
        },
        theme: { mode: dark ? 'dark' : 'light' },
        colors: [serviceColors.mail, serviceColors.disk, serviceColors.messenger, serviceColors.telemost],
        dataLabels: { enabled: false },
        stroke: { curve: 'smooth', width: 2.5 },
        fill: {
            type: 'gradient',
            gradient: { shadeIntensity: 1, opacityFrom: 0.14, opacityTo: 0.0 }
        },
        markers: {
            size: points.length <= 2 ? 4 : 0,
            strokeWidth: 0
        },
        series: [
            { name: 'Почта (отпр. + прочит.)', data: mailSeries },
            { name: 'Диск (загр. + скач. + просм.)', data: diskSeries },
            { name: 'Мессенджер (звонки + чаты)', data: messengerSeries },
            { name: 'Телемост (встречи)', data: telemostSeries }
        ],
        xaxis: {
            categories: categories,
            axisBorder: { show: false },
            axisTicks: { show: false },
            labels: { style: { colors: labelColor } }
        },
        yaxis: {
            labels: {
                style: { colors: labelColor },
                formatter: (val) => numFmt.format(Math.round(val))
            }
        },
        grid: { borderColor: gridColor, strokeDashArray: 3 },
        legend: { position: 'top', horizontalAlign: 'left', labels: { colors: legendColor } },
        tooltip: { theme: dark ? 'dark' : 'light' }
    };

    if (state.dailyChart) {
        state.dailyChart.destroy();
    }
    state.dailyChart = new ApexCharts(document.querySelector('#chart-daily'), options);
    state.dailyChart.render();
}

function renderDonutChart(kpi) {
    const dark = isDarkTheme();
    const legendColor = dark ? '#cbd5e1' : '#334155';
    const strokeColor = dark ? '#0f172a' : '#ffffff';
    const totalLabelColor = dark ? '#94a3b8' : '#64748b';
    const totalValueColor = dark ? '#f8fafc' : '#0f172a';

    const mailTotal = (kpi.mail_sent || 0) + (kpi.mail_read || 0);
    const diskTotal = (kpi.disk_uploaded || 0) + (kpi.disk_downloaded || 0) + (kpi.disk_views || 0);
    const messengerTotal = (kpi.messenger_calls || 0) + (kpi.messenger_chats || 0);
    const telemostTotal = kpi.telemost_conferences || 0;

    const options = {
        chart: {
            type: 'donut',
            height: 290,
            background: 'transparent'
        },
        theme: { mode: dark ? 'dark' : 'light' },
        colors: [serviceColors.mail, serviceColors.disk, serviceColors.messenger, serviceColors.telemost],
        labels: ['Почта', 'Диск', 'Мессенджер', 'Телемост'],
        series: [mailTotal, diskTotal, messengerTotal, telemostTotal],
        stroke: { show: true, colors: [strokeColor], width: 2 },
        dataLabels: { enabled: true, dropShadow: { enabled: false } },
        legend: { position: 'bottom', labels: { colors: legendColor } },
        plotOptions: {
            pie: {
                donut: {
                    size: '66%',
                    labels: {
                        show: true,
                        name: { color: totalLabelColor },
                        value: {
                            color: totalValueColor,
                            formatter: (val) => numFmt.format(Number(val))
                        },
                        total: {
                            show: true,
                            label: 'Всего операций',
                            color: totalLabelColor,
                            formatter: (w) => {
                                const sum = w.globals.seriesTotals.reduce((a, b) => a + b, 0);
                                return numFmt.format(sum);
                            }
                        }
                    }
                }
            }
        }
    };

    if (state.donutChart) {
        state.donutChart.destroy();
    }
    state.donutChart = new ApexCharts(document.querySelector('#chart-donut'), options);
    state.donutChart.render();
}

async function loadUsers() {
    try {
        const params = buildDateParams();
        if (state.usersSearch) params.set('search', state.usersSearch);
        params.set('limit', state.usersLimit);
        params.set('offset', state.usersOffset);

        const res = await fetch(`/api/users?${params.toString()}`);
        const data = await res.json();

        state.usersTotal = data.total || 0;
        renderUsersTable(data.items || []);
        updateUsersPagination();
    } catch (err) {
        console.error('Failed to load users list:', err);
    }
}

function renderUsersTable(users) {
    const tbody = document.getElementById('users-tbody');
    if (users.length === 0) {
        tbody.innerHTML = '<tr><td colspan="7" class="py-8 text-center text-slate-400 dark:text-slate-500">Сотрудники не найдены</td></tr>';
        return;
    }

    tbody.innerHTML = users.map(u => {
        const badges = [];
        if (u.is_admin) badges.push('<span class="px-2 py-0.5 text-[11px] rounded bg-rose-500/10 text-rose-700 dark:bg-rose-500/15 dark:text-rose-400 border border-rose-500/25">Администратор</span>');
        if (u.is_manager) badges.push('<span class="px-2 py-0.5 text-[11px] rounded bg-blue-500/10 text-blue-700 dark:bg-blue-500/15 dark:text-blue-400 border border-blue-500/25">Руководитель</span>');
        if (badges.length === 0) badges.push('<span class="px-2 py-0.5 text-[11px] rounded bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-400">Сотрудник</span>');

        return `
            <tr data-user-id="${escapeHtml(u.user_id)}" class="hover:bg-slate-50 dark:hover:bg-slate-850/80 transition cursor-pointer">
                <td class="py-3 px-5">
                    <div class="font-medium text-slate-900 dark:text-white">${escapeHtml(u.name || u.nickname)}</div>
                    <div class="text-xs text-slate-500 dark:text-slate-400">@${escapeHtml(u.nickname)} • ID ${escapeHtml(u.user_id)}</div>
                </td>
                <td class="py-3 px-4">
                    <div class="flex flex-wrap gap-1">${badges.join('')}</div>
                </td>
                <td class="py-3 px-4 text-right text-slate-700 dark:text-slate-200">${numFmt.format(u.mail_sent)} / ${numFmt.format(u.mail_received)}</td>
                <td class="py-3 px-4 text-right text-slate-700 dark:text-slate-200">${numFmt.format(u.disk_actions)}</td>
                <td class="py-3 px-4 text-right text-slate-700 dark:text-slate-200">${numFmt.format(u.messenger_calls)} / ${numFmt.format(u.messenger_chats)}</td>
                <td class="py-3 px-4 text-right text-slate-900 dark:text-slate-100 font-medium">${numFmt.format(u.telemost_count)} (${numFmt.format(u.telemost_minutes)} мин.)</td>
                <td class="py-3 px-5 text-right">
                    <span class="text-xs text-blue-600 dark:text-blue-400 hover:underline font-medium">Подробнее</span>
                </td>
            </tr>
        `;
    }).join('');
}

function updateUsersPagination() {
    const start = state.usersTotal === 0 ? 0 : state.usersOffset + 1;
    const end = Math.min(state.usersOffset + state.usersLimit, state.usersTotal);
    document.getElementById('users-pagination-info').textContent =
        `Показано ${numFmt.format(start)}–${numFmt.format(end)} из ${numFmt.format(state.usersTotal)}`;

    document.getElementById('users-prev').disabled = state.usersOffset === 0;
    document.getElementById('users-next').disabled = state.usersOffset + state.usersLimit >= state.usersTotal;
}

async function openUserModal(userID) {
    state.selectedModalUserID = userID;
    const modal = document.getElementById('user-modal');
    modal.classList.remove('hidden');

    try {
        const params = buildDateParams();
        const res = await fetch(`/api/users/${encodeURIComponent(userID)}/stats?${params.toString()}`);
        const detail = await res.json();

        const u = detail.user;
        document.getElementById('modal-user-name').textContent = u.name || u.nickname;
        document.getElementById('modal-user-meta').textContent =
            `@${u.nickname} • ID ${u.user_id} • Тип учётной записи: ${u.account_type || 'domain'}`;

        const badges = [];
        if (u.is_admin) badges.push('<span class="px-2 py-0.5 text-xs rounded bg-rose-500/15 text-rose-700 dark:bg-rose-500/20 dark:text-rose-300">Администратор</span>');
        if (u.is_manager) badges.push('<span class="px-2 py-0.5 text-xs rounded bg-blue-500/15 text-blue-700 dark:bg-blue-500/20 dark:text-blue-300">Руководитель</span>');
        badges.push(u.is_enabled
            ? '<span class="px-2 py-0.5 text-xs rounded bg-emerald-500/15 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300">Активен за 30 дней</span>'
            : '<span class="px-2 py-0.5 text-xs rounded bg-slate-200 text-slate-600 dark:bg-slate-700 dark:text-slate-300">Неактивен</span>'
        );
        document.getElementById('modal-user-badges').innerHTML = badges.join('');

        state.lastModalStats = detail.stats || [];
        renderUserLastUsage(state.lastModalStats);
        renderUserModalStats(state.lastModalStats);
    } catch (err) {
        console.error('Failed to load employee details:', err);
    }
}

function renderUserLastUsage(stats) {
    const container = document.getElementById('modal-last-usage');
    const latest = stats.length > 0 ? stats[stats.length - 1] : {};
    const fmtDate = (val) => (val ? String(val).slice(0, 10) : 'нет данных');

    const items = [
        { label: 'Почта — последний вход', val: fmtDate(latest.mail_last_usage_date) },
        { label: 'Диск — последний вход', val: fmtDate(latest.disk_last_usage_date) },
        { label: 'Мессенджер — последний вход', val: fmtDate(latest.messenger_last_usage_date) },
        { label: 'Телемост — последний вход', val: fmtDate(latest.telemost_last_usage_date) }
    ];

    container.innerHTML = items.map(it => `
        <div class="bg-slate-50 dark:bg-slate-850 border border-slate-200 dark:border-slate-800 rounded-lg px-3 py-2">
            <div class="text-[11px] text-slate-500 dark:text-slate-400">${it.label}</div>
            <div class="font-medium text-slate-800 dark:text-slate-200 mt-0.5 tabular-nums">${it.val}</div>
        </div>
    `).join('');
}

function renderUserModalStats(stats) {
    const tbody = document.getElementById('modal-stats-tbody');
    if (stats.length === 0) {
        tbody.innerHTML = '<tr><td colspan="15" class="py-6 text-center text-slate-400 dark:text-slate-500">Нет данных за выбранный период</td></tr>';
        if (state.modalChart) state.modalChart.destroy();
        return;
    }

    const dark = isDarkTheme();
    const labelColor = dark ? '#94a3b8' : '#64748b';
    const gridColor = dark ? '#1e293b' : '#e2e8f0';

    const dates = [];
    const mailData = [];
    const diskData = [];
    const telemostData = [];

    tbody.innerHTML = stats.map(s => {
        const dateStr = s.stat_date.slice(0, 10);
        dates.push(dateStr);
        mailData.push(s.mail_sent_letters_count + s.mail_read_letters_count);
        diskData.push(s.disk_uploaded_files_count + s.disk_downloaded_files_count + s.disk_file_views_count);
        telemostData.push(s.telemost_conferences_total_time_minutes);

        const streamsTotal = s.telemost_live_streams_count + s.telemost_live_streams_created_count;

        return `
            <tr class="hover:bg-slate-50 dark:hover:bg-slate-850/60">
                <td class="py-2 px-3 text-slate-700 dark:text-slate-300 border-r border-slate-200 dark:border-slate-800 whitespace-nowrap">${dateStr}</td>
                <td class="py-2 px-2 text-right">${s.mail_sent_letters_count}</td>
                <td class="py-2 px-2 text-right">${s.mail_received_letters_count}</td>
                <td class="py-2 px-2 text-right">${s.mail_read_letters_count}</td>
                <td class="py-2 px-2 text-right border-r border-slate-200 dark:border-slate-800">${s.mail_replied_letters_count}</td>
                <td class="py-2 px-2 text-right">${s.disk_uploaded_files_count}</td>
                <td class="py-2 px-2 text-right">${s.disk_downloaded_files_count}</td>
                <td class="py-2 px-2 text-right border-r border-slate-200 dark:border-slate-800">${s.disk_file_views_count}</td>
                <td class="py-2 px-2 text-right">${s.messenger_calls_count}</td>
                <td class="py-2 px-2 text-right">${s.messenger_chats_created_count}</td>
                <td class="py-2 px-2 text-right border-r border-slate-200 dark:border-slate-800">${s.messenger_channels_created_count}</td>
                <td class="py-2 px-2 text-right">${s.telemost_conferences_count}</td>
                <td class="py-2 px-2 text-right">${s.telemost_conferences_created_count}</td>
                <td class="py-2 px-2 text-right font-medium text-violet-600 dark:text-violet-400 whitespace-nowrap">${s.telemost_conferences_total_time_minutes} (${s.telemost_conferences_average_time_minutes})</td>
                <td class="py-2 px-2 text-right">${streamsTotal}</td>
            </tr>
        `;
    }).join('');

    const options = {
        chart: { type: 'bar', height: 210, background: 'transparent', toolbar: { show: false } },
        theme: { mode: dark ? 'dark' : 'light' },
        colors: [serviceColors.mail, serviceColors.disk, serviceColors.telemost],
        series: [
            { name: 'Почта (операции)', data: mailData },
            { name: 'Диск (операции)', data: diskData },
            { name: 'Телемост (мин.)', data: telemostData }
        ],
        xaxis: { categories: dates, labels: { style: { colors: labelColor } } },
        yaxis: { labels: { style: { colors: labelColor } } },
        grid: { borderColor: gridColor, strokeDashArray: 3 },
        dataLabels: { enabled: false },
        tooltip: { theme: dark ? 'dark' : 'light' }
    };

    if (state.modalChart) {
        state.modalChart.destroy();
    }
    state.modalChart = new ApexCharts(document.querySelector('#modal-user-chart'), options);
    state.modalChart.render();
}

function closeUserModal() {
    document.getElementById('user-modal').classList.add('hidden');
}

async function loadAuditLogs() {
    try {
        const params = buildDateParams();
        if (state.auditUserID) params.set('user_id', state.auditUserID);
        if (state.auditEventType) params.set('event_type', state.auditEventType);
        params.set('limit', state.auditLimit);
        params.set('offset', state.auditOffset);

        const res = await fetch(`/api/audit-logs?${params.toString()}`);
        const data = await res.json();

        state.auditTotal = data.total || 0;
        renderAuditTable(data.items || []);
        updateAuditPagination();
    } catch (err) {
        console.error('Failed to load audit logs:', err);
    }
}

function renderAuditTable(items) {
    const tbody = document.getElementById('audit-tbody');
    if (items.length === 0) {
        tbody.innerHTML = '<tr><td colspan="4" class="py-8 text-center text-slate-400 dark:text-slate-500">Аудит-события за выбранный период не найдены</td></tr>';
        return;
    }

    tbody.innerHTML = items.map(ev => {
        const ts = ev.event_timestamp ? ev.event_timestamp.replace('T', ' ').slice(0, 19) : '—';
        const isDisk = (ev.event_type || '').startsWith('disk');
        const badgeClass = isDisk
            ? 'bg-blue-500/10 text-blue-700 dark:bg-blue-500/15 dark:text-blue-400 border-blue-500/25'
            : 'bg-orange-500/10 text-orange-700 dark:bg-orange-500/15 dark:text-orange-400 border-orange-500/25';

        const jsonStr = JSON.stringify(ev.details || {}, null, 2);

        return `
            <tr class="hover:bg-slate-50 dark:hover:bg-slate-850/60 align-top">
                <td class="py-3 px-5 text-xs text-slate-600 dark:text-slate-300 whitespace-nowrap tabular-nums">${escapeHtml(ts)}</td>
                <td class="py-3 px-4 text-xs text-slate-800 dark:text-slate-200 tabular-nums">${escapeHtml(ev.user_id || '—')}</td>
                <td class="py-3 px-4">
                    <span class="px-2.5 py-0.5 text-xs rounded border ${badgeClass}">${escapeHtml(ev.event_type)}</span>
                </td>
                <td class="py-3 px-5">
                    <details class="text-xs text-slate-500 dark:text-slate-400">
                        <summary class="cursor-pointer hover:text-slate-800 dark:hover:text-slate-200 select-none">Показать JSON события</summary>
                        <pre class="mt-2 p-3 rounded-lg bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 text-[11px] text-slate-800 dark:text-slate-300 overflow-x-auto max-w-xl">${escapeHtml(jsonStr)}</pre>
                    </details>
                </td>
            </tr>
        `;
    }).join('');
}

function updateAuditPagination() {
    const start = state.auditTotal === 0 ? 0 : state.auditOffset + 1;
    const end = Math.min(state.auditOffset + state.auditLimit, state.auditTotal);
    document.getElementById('audit-pagination-info').textContent =
        `Показано ${numFmt.format(start)}–${numFmt.format(end)} из ${numFmt.format(state.auditTotal)}`;

    document.getElementById('audit-prev').disabled = state.auditOffset === 0;
    document.getElementById('audit-next').disabled = state.auditOffset + state.auditLimit >= state.auditTotal;
}

function escapeHtml(str) {
    return String(str)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#39;');
}