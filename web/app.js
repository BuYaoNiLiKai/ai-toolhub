// ==================== API Config ====================
const API_BASE = '';
const API_TIMEOUT = 15000; // 15秒超时

// ==================== State ====================
const state = {
    token: null,
    user: null,
    currentPage: 'dashboard',
    toolsPage: 1,
    toolsPageSize: 20,
    toolsTotal: 0,
    logsPage: 1,
    logsPageSize: 20,
    logsTotal: 0,
    editingToolId: null,
};

// ==================== Log Detail Cache ====================
const logDetailCache = new Map();

// ==================== Helpers ====================
function $(sel) { return document.querySelector(sel); }
function $$(sel) { return document.querySelectorAll(sel); }

async function api(path, options = {}) {
    const headers = { 'Content-Type': 'application/json', ...options.headers };
    if (state.token) headers['Authorization'] = `Bearer ${state.token}`;

    const controller = new AbortController();
    const timeoutId = setTimeout(() => controller.abort(), API_TIMEOUT);

    try {
        const res = await fetch(`${API_BASE}${path}`, {
            ...options,
            headers,
            signal: controller.signal,
        });
        clearTimeout(timeoutId);

        // 401 Token 过期，自动登出
        if (res.status === 401) {
            clearAuth();
            showToast('登录已过期，请重新登录', 'error');
            throw new Error('登录已过期');
        }

        const data = await res.json();
        if (!res.ok) throw new Error(data.message || `HTTP ${res.status}`);
        return data;
    } catch (err) {
        clearTimeout(timeoutId);
        if (err.name === 'AbortError') {
            throw new Error('请求超时，请稍后重试');
        }
        throw err;
    }
}

function clearAuth() {
    state.token = null;
    state.user = null;
    localStorage.removeItem('ai_toolhub_token');
    localStorage.removeItem('ai_toolhub_user');
    $('#mainPage').style.display = 'none';
    $('#authPage').style.display = 'flex';
}

function showToast(message, type = 'info') {
    const toast = $('#toast');
    toast.textContent = message;
    toast.className = `toast toast-${type}`;
    toast.style.display = 'block';
    clearTimeout(toast._timeout);
    toast._timeout = setTimeout(() => { toast.style.display = 'none'; }, 3000);
}

function formatDate(dateStr) {
    if (!dateStr) return '--';
    const d = new Date(dateStr);
    return d.toLocaleString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' });
}

// ==================== Error Boundary ====================
async function safeExecute(fn, errorMsg) {
    try {
        await fn();
    } catch (err) {
        console.error(errorMsg, err);
        showToast(errorMsg, 'error');
    }
}

// ==================== Auth ====================
$('#loginForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    const btn = $('#loginBtn');
    btn.disabled = true;
    btn.innerHTML = '<span class="spinner"></span> 登录中...';
    $('#loginError').style.display = 'none';

    try {
        const username = $('#loginUsername').value.trim();
        const password = $('#loginPassword').value.trim();
        const res = await api('/api/auth/login', {
            method: 'POST',
            body: JSON.stringify({ username, password }),
        });
        state.token = res.data.token;
        state.user = res.data.user;
        localStorage.setItem('ai_toolhub_token', res.data.token);
        localStorage.setItem('ai_toolhub_user', JSON.stringify(res.data.user));
        showMain();
        showToast('登录成功', 'success');
    } catch (err) {
        $('#loginError').textContent = err.message;
        $('#loginError').style.display = 'block';
    } finally {
        btn.disabled = false;
        btn.textContent = '登 录';
    }
});

$('#registerForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    const btn = $('#registerBtn');
    btn.disabled = true;
    btn.innerHTML = '<span class="spinner"></span> 注册中...';
    $('#registerError').style.display = 'none';
    $('#registerSuccess').style.display = 'none';

    try {
        const username = $('#regUsername').value.trim();
        const email = $('#regEmail').value.trim();
        const password = $('#regPassword').value.trim();

        // 前端校验
        const validationError = validateRegistration(username, email, password);
        if (validationError) {
            $('#registerError').textContent = validationError;
            $('#registerError').style.display = 'block';
            btn.disabled = false;
            btn.textContent = '注 册';
            return;
        }

        await api('/api/auth/register', {
            method: 'POST',
            body: JSON.stringify({ username, email, password }),
        });
        $('#registerSuccess').textContent = '注册成功！请切换到登录页面登录。';
        $('#registerSuccess').style.display = 'block';
        $('#regUsername').value = '';
        $('#regEmail').value = '';
        $('#regPassword').value = '';
        // Auto switch to login after 1.5s
        setTimeout(() => switchAuthTab('login'), 1500);
    } catch (err) {
        $('#registerError').textContent = err.message;
        $('#registerError').style.display = 'block';
    } finally {
        btn.disabled = false;
        btn.textContent = '注 册';
    }
});

function validateRegistration(username, email, password) {
    if (username.length < 3) return '用户名至少需要3个字符';
    if (!/^[a-zA-Z0-9_-]+$/.test(username)) return '用户名只能包含字母、数字、下划线和连字符';
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) return '邮箱格式不正确';
    if (password.length < 6) return '密码至少需要6个字符';
    return null;
}

// Auth tabs
$$('.auth-tab').forEach(tab => {
    tab.addEventListener('click', () => switchAuthTab(tab.dataset.tab));
});

function switchAuthTab(tab) {
    $$('.auth-tab').forEach(t => t.classList.toggle('active', t.dataset.tab === tab));
    $$('.auth-form').forEach(f => f.classList.toggle('active', f.id === `${tab}Form`));
    $('#loginError').style.display = 'none';
    $('#registerError').style.display = 'none';
    $('#registerSuccess').style.display = 'none';
    // Auto focus
    setTimeout(() => {
        const input = tab === 'login' ? $('#loginUsername') : $('#regUsername');
        if (input) input.focus();
    }, 100);
}

// Logout
$('#logoutBtn').addEventListener('click', () => {
    clearAuth();
    showToast('已退出登录', 'info');
});

// ==================== Navigation ====================
$$('.nav-item').forEach(item => {
    item.addEventListener('click', (e) => {
        e.preventDefault();
        const page = item.dataset.page;
        navigateTo(page);
    });
});

function navigateTo(page) {
    state.currentPage = page;
    $$('.nav-item').forEach(n => n.classList.toggle('active', n.dataset.page === page));
    $$('.page').forEach(p => p.classList.toggle('active', p.id === `page${capitalize(page)}`));
    if (page === 'dashboard') safeExecute(loadDashboard, '加载仪表盘失败');
    else if (page === 'tools') safeExecute(loadTools, '加载工具列表失败');
    else if (page === 'logs') safeExecute(loadLogs, '加载日志列表失败');
}

function capitalize(s) { return s.charAt(0).toUpperCase() + s.slice(1); }

// ==================== Main Page ====================
function showMain() {
    $('#authPage').style.display = 'none';
    $('#mainPage').style.display = 'flex';
    const initial = state.user.username.charAt(0).toUpperCase();
    $('#userAvatar').textContent = initial;
    $('#sidebarUsername').textContent = state.user.username;
    $('#sidebarRole').textContent = state.user.role === 'admin' ? '管理员' : '用户';
    navigateTo('dashboard');
    // Auto focus first input on login form next time
    setTimeout(() => $('#loginUsername')?.focus(), 100);
}

// ==================== Dashboard ====================
async function loadDashboard() {
    // 显示加载状态
    const statIds = ['statTotalCalls', 'statSuccessRate', 'statAvgDuration', 'statActiveTools'];
    statIds.forEach(id => { $(`#${id}`).textContent = '...'; });
    ['detailTotalTools', 'detailActiveTools', 'detailErrorCalls', 'detailP99'].forEach(
        id => { $(`#${id}`).textContent = '...'; }
    );

    const res = await api('/api/stats');
    const stats = res.data;
    $('#statTotalCalls').textContent = (stats.total_calls || 0).toLocaleString();
    $('#statSuccessRate').textContent = (stats.success_rate || 0).toFixed(1) + '%';
    $('#statAvgDuration').textContent = Math.round(stats.avg_duration_ms || 0) + 'ms';
    $('#statActiveTools').textContent = stats.active_tools || '0';
    $('#detailTotalTools').textContent = stats.total_tools || '0';
    $('#detailActiveTools').textContent = stats.active_tools || '0';
    $('#detailErrorCalls').textContent = stats.error_calls || '0';
    $('#detailP99').textContent = (stats.p99_duration_ms || 0) + 'ms';
}

// ==================== Tools ====================
async function loadTools() {
    const category = $('#toolCategoryFilter').value;
    try {
        const res = await api(`/api/tools?category=${encodeURIComponent(category)}&page=${state.toolsPage}&page_size=${state.toolsPageSize}`);
        const data = res.data;
        state.toolsTotal = data.total || 0;
        renderToolsTable(data.items || []);
        renderPagination('tools', state.toolsPage, Math.ceil(state.toolsTotal / state.toolsPageSize));
    } catch (err) {
        $('#toolsTableBody').innerHTML = '<tr><td colspan="7" class="empty-state">加载失败: ' + escapeHtml(err.message) + '</td></tr>';
    }
}

function renderToolsTable(tools) {
    if (tools.length === 0) {
        $('#toolsTableBody').innerHTML = '<tr><td colspan="7" class="empty-state">暂无工具数据</td></tr>';
        return;
    }
    $('#toolsTableBody').innerHTML = tools.map(t => `
        <tr>
            <td>${t.id}</td>
            <td><code>${escapeHtml(t.name)}</code></td>
            <td>${escapeHtml(t.display_name)}</td>
            <td><span class="badge badge-info">${escapeHtml(t.category)}</span></td>
            <td>
                <label class="toggle" title="${t.enabled ? '已启用' : '已禁用'}">
                    <input type="checkbox" ${t.enabled ? 'checked' : ''} data-tool-id="${t.id}" data-action="toggle">
                    <span class="toggle-slider"></span>
                </label>
            </td>
            <td>${formatDate(t.created_at)}</td>
            <td>
                <div class="action-btns">
                    <button class="btn btn-outline btn-sm" data-tool-id="${t.id}" data-action="edit">编辑</button>
                    <button class="btn btn-danger btn-sm" data-tool-id="${t.id}" data-action="delete">删除</button>
                </div>
            </td>
        </tr>
    `).join('');
}

async function toggleTool(id, enabled) {
    const checkbox = document.querySelector(`input[data-tool-id="${id}"][data-action="toggle"]`);
    const previousState = !enabled;
    try {
        await api(`/api/tools/${id}`, {
            method: 'PUT',
            body: JSON.stringify({ enabled }),
        });
        showToast(`工具已${enabled ? '启用' : '禁用'}`, 'success');
    } catch (err) {
        // 恢复 UI 状态，而非重新加载整个列表
        if (checkbox) checkbox.checked = previousState;
        showToast('操作失败: ' + escapeHtml(err.message), 'error');
    }
}

async function deleteTool(id) {
    if (!confirm('确定要删除这个工具吗？此操作不可恢复。')) return;
    try {
        await api(`/api/tools/${id}`, { method: 'DELETE' });
        showToast('工具已删除', 'success');
        loadTools();
    } catch (err) {
        showToast('删除失败: ' + escapeHtml(err.message), 'error');
    }
}

// Create / Edit Tool Modal
$('#createToolBtn').addEventListener('click', () => openToolModal());
$('#closeToolModal').addEventListener('click', closeToolModal);
$('#cancelToolModal').addEventListener('click', closeToolModal);

function openToolModal(tool = null) {
    $('#toolModalError').style.display = 'none';
    if (tool) {
        state.editingToolId = tool.id;
        $('#toolModalTitle').textContent = '编辑工具';
        $('#toolName').value = tool.name;
        $('#toolName').disabled = true;
        $('#toolDisplayName').value = tool.display_name;
        $('#toolDescription').value = tool.description || '';
        $('#toolCategory').value = tool.category;
    } else {
        state.editingToolId = null;
        $('#toolModalTitle').textContent = '创建工具';
        $('#toolName').value = '';
        $('#toolName').disabled = false;
        $('#toolDisplayName').value = '';
        $('#toolDescription').value = '';
        $('#toolCategory').value = 'custom';
    }
    $('#toolModal').style.display = 'flex';
    // Auto focus
    setTimeout(() => (tool ? $('#toolDisplayName') : $('#toolName')).focus(), 100);
}

function closeToolModal() {
    $('#toolModal').style.display = 'none';
    state.editingToolId = null;
}

$('#toolForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    const btn = $('#saveToolBtn');
    btn.disabled = true;
    btn.innerHTML = '<span class="spinner"></span> 保存中...';
    $('#toolModalError').style.display = 'none';

    const body = {
        name: $('#toolName').value.trim(),
        display_name: $('#toolDisplayName').value.trim(),
        description: $('#toolDescription').value.trim(),
        category: $('#toolCategory').value,
    };

    try {
        if (state.editingToolId) {
            await api(`/api/tools/${state.editingToolId}`, {
                method: 'PUT',
                body: JSON.stringify({
                    display_name: body.display_name,
                    description: body.description,
                    category: body.category,
                }),
            });
            showToast('工具更新成功', 'success');
        } else {
            await api('/api/tools', { method: 'POST', body: JSON.stringify(body) });
            showToast('工具创建成功', 'success');
        }
        closeToolModal();
        loadTools();
    } catch (err) {
        $('#toolModalError').textContent = err.message;
        $('#toolModalError').style.display = 'block';
    } finally {
        btn.disabled = false;
        btn.textContent = '保存';
    }
});

// ==================== Event Delegation for Tools Table ====================
// 替代内联事件 onchange/onclick，防止 XSS 注入
$('#toolsTableBody').addEventListener('change', (e) => {
    const checkbox = e.target.closest('input[type="checkbox"][data-action="toggle"]');
    if (checkbox) {
        const id = parseInt(checkbox.dataset.toolId);
        if (!isNaN(id)) toggleTool(id, checkbox.checked);
    }
});

$('#toolsTableBody').addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-action]');
    if (!btn) return;
    const id = parseInt(btn.dataset.toolId);
    if (isNaN(id)) return;

    const action = btn.dataset.action;
    if (action === 'edit') editTool(id);
    else if (action === 'delete') deleteTool(id);
});

async function editTool(id) {
    try {
        const res = await api(`/api/tools/${id}`);
        openToolModal(res.data);
    } catch (err) {
        showToast('获取工具详情失败: ' + escapeHtml(err.message), 'error');
    }
}

$('#toolCategoryFilter').addEventListener('change', () => {
    state.toolsPage = 1;
    loadTools();
});
$('#refreshTools').addEventListener('click', () => loadTools());

// ==================== Logs ====================
async function loadLogs() {
    const toolName = $('#logToolName').value.trim();
    const isError = $('#logIsError').value;
    const params = new URLSearchParams({
        page: state.logsPage,
        page_size: state.logsPageSize,
    });
    if (toolName) params.set('tool_name', toolName);
    if (isError) params.set('is_error', isError);

    try {
        const res = await api(`/api/logs?${params.toString()}`);
        const data = res.data;
        state.logsTotal = data.total || 0;
        renderLogsTable(data.items || []);
        renderPagination('logs', state.logsPage, Math.ceil(state.logsTotal / state.logsPageSize));
    } catch (err) {
        $('#logsTableBody').innerHTML = '<tr><td colspan="7" class="empty-state">加载失败: ' + escapeHtml(err.message) + '</td></tr>';
    }
}

function renderLogsTable(logs) {
    // 缓存日志数据，避免 showLogDetail 重复请求
    logs.forEach(l => logDetailCache.set(l.id, l));

    if (logs.length === 0) {
        $('#logsTableBody').innerHTML = '<tr><td colspan="7" class="empty-state">暂无日志记录</td></tr>';
        return;
    }
    $('#logsTableBody').innerHTML = logs.map(l => `
        <tr>
            <td>${l.id}</td>
            <td><code>${escapeHtml(l.tool_name)}</code></td>
            <td>${l.user_id || '--'}</td>
            <td>${l.duration_ms}ms</td>
            <td>${l.is_error
                ? '<span class="badge badge-danger">失败</span>'
                : '<span class="badge badge-success">成功</span>'}
            </td>
            <td>${formatDate(l.created_at)}</td>
            <td><button class="btn btn-outline btn-sm" data-log-id="${l.id}" data-action="log-detail">详情</button></td>
        </tr>
    `).join('');
}

// 事件委托：日志表格中的"详情"按钮
$('#logsTableBody').addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-action="log-detail"]');
    if (!btn) return;
    const id = parseInt(btn.dataset.logId);
    if (!isNaN(id)) showLogDetail(id);
});

async function showLogDetail(id) {
    try {
        // 优先从缓存中获取
        let log = logDetailCache.get(id);
        if (!log) {
            // 缓存未命中，尝试单独查询（当前后端无单条接口，fallback到列表第一页）
            // 如果后端后续新增 GET /api/logs/:id，可替换此处
            const res = await api(`/api/logs?page=1&page_size=100`);
            log = (res.data.items || []).find(l => l.id === id);
            if (log) {
                logDetailCache.set(log.id, log);
            }
        }
        if (!log) throw new Error('未找到该日志');

        $('#logDetailContent').innerHTML = `
            <div class="detail-section">
                <h4>基本信息</h4>
                <table class="stats-table">
                    <tr><td>日志ID</td><td>${log.id}</td></tr>
                    <tr><td>工具名称</td><td><code>${escapeHtml(log.tool_name)}</code></td></tr>
                    <tr><td>用户ID</td><td>${log.user_id || '--'}</td></tr>
                    <tr><td>耗时</td><td>${log.duration_ms}ms</td></tr>
                    <tr><td>状态</td><td>${log.is_error ? '❌ 失败' : '✅ 成功'}</td></tr>
                    <tr><td>调用时间</td><td>${formatDate(log.created_at)}</td></tr>
                </table>
            </div>
            <div class="detail-section">
                <h4>请求参数</h4>
                <pre>${escapeHtml(formatJson(log.params))}</pre>
            </div>
            <div class="detail-section">
                <h4>返回结果</h4>
                <pre>${escapeHtml(formatJson(log.result))}</pre>
            </div>
        `;
        $('#logDetailModal').style.display = 'flex';
    } catch (err) {
        showToast('获取日志详情失败: ' + escapeHtml(err.message), 'error');
    }
}

function formatJson(str) {
    if (!str) return '(空)';
    try { return JSON.stringify(JSON.parse(str), null, 2); }
    catch { return str; }
}

$('#closeLogDetail').addEventListener('click', () => { $('#logDetailModal').style.display = 'none'; });
$('#logDetailModal').addEventListener('click', (e) => {
    if (e.target === $('#logDetailModal')) $('#logDetailModal').style.display = 'none';
});
$('#searchLogs').addEventListener('click', () => {
    state.logsPage = 1;
    loadLogs();
});
$('#refreshLogs').addEventListener('click', () => loadLogs());

// ==================== Pagination (事件委托) ====================
function renderPagination(type, currentPage, totalPages) {
    const container = $(`#${type}Pagination`);
    if (totalPages <= 1) {
        container.innerHTML = '';
        return;
    }
    let html = '';
    html += `<button ${currentPage <= 1 ? 'disabled' : ''} data-page="${currentPage - 1}" data-pagination="${type}">上一页</button>`;
    for (let i = 1; i <= totalPages; i++) {
        if (i === 1 || i === totalPages || (i >= currentPage - 2 && i <= currentPage + 2)) {
            html += `<button class="${i === currentPage ? 'active' : ''}" data-page="${i}" data-pagination="${type}">${i}</button>`;
        } else if (i === currentPage - 3 || i === currentPage + 3) {
            html += '<button disabled>...</button>';
        }
    }
    html += `<button ${currentPage >= totalPages ? 'disabled' : ''} data-page="${currentPage + 1}" data-pagination="${type}">下一页</button>`;
    container.innerHTML = html;
}

// 分页事件委托（全局绑定一次，避免事件累积）
document.addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-pagination][data-page]');
    if (!btn || btn.disabled) return;
    const page = parseInt(btn.dataset.page);
    const type = btn.dataset.pagination;
    if (type === 'tools') {
        state.toolsPage = page;
        loadTools();
    } else if (type === 'logs') {
        state.logsPage = page;
        loadLogs();
    }
});

// ==================== Modal overlay click ====================
$('#toolModal').addEventListener('click', (e) => {
    if (e.target === $('#toolModal')) closeToolModal();
});

// ==================== Escape key ====================
document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
        closeToolModal();
        $('#logDetailModal').style.display = 'none';
    }
});

// ==================== Utils ====================
const HTML_ENTITIES = {
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;',
};
function escapeHtml(str) {
    if (!str) return '';
    return String(str).replace(/[&<>"']/g, ch => HTML_ENTITIES[ch]);
}

// ==================== Online/Offline Detection ====================
window.addEventListener('online', () => showToast('网络已恢复', 'success'));
window.addEventListener('offline', () => showToast('网络已断开', 'error'));

// ==================== Init ====================
(function init() {
    const savedToken = localStorage.getItem('ai_toolhub_token');
    const savedUser = localStorage.getItem('ai_toolhub_user');
    if (savedToken && savedUser) {
        state.token = savedToken;
        state.user = JSON.parse(savedUser);
        // Verify token is still valid
        api('/api/auth/profile').then(() => {
            showMain();
        }).catch(() => {
            clearAuth();
        });
    }
})();
