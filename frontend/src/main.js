import './style.css';

// Import Go functions
import {
    UploadImage,
    GetHistory,
    SaveHistory,
    GenerateImage,
    DeleteHistoryItem,
    GetImage,
    GetAPIKey,
    SaveAPIKey,
    SaveImage,
    OpenFolder,
    OpenImage
} from '../wailsjs/go/main/App';

// State
let currentReferenceImages = []; // 改为数组
let historyData = [];

// Toast utility
function showToast(title, message, type = 'accent') {
    const container = document.getElementById('toastContainer');
    const toast = document.createElement('div');
    toast.className = `toast ${type}`;
    
    // Icon based on type
    let icon = 'ℹ️';
    if (type === 'success') icon = '✅';
    if (type === 'error') icon = '❌';
    if (type === 'warning') icon = '⚠️';

    toast.innerHTML = `
        <div class="toast-icon">${icon}</div>
        <div class="toast-content">
            <div class="toast-title">${title}</div>
            <div class="toast-message">${message}</div>
        </div>
        <div class="toast-close">×</div>
    `;

    container.appendChild(toast);

    // Auto remove
    const timer = setTimeout(() => {
        toast.style.opacity = '0';
        toast.style.transform = 'translateX(100%)';
        setTimeout(() => toast.remove(), 300);
    }, 5000);

    // Manual close
    toast.querySelector('.toast-close').onclick = () => {
        clearTimeout(timer);
        toast.remove();
    };
}

// DOM Elements
const uploadArea = document.getElementById('uploadArea');
const fileInput = document.getElementById('fileInput');
const uploadPlaceholder = document.getElementById('uploadPlaceholder');
const uploadGallery = document.getElementById('uploadGallery');
const promptInput = document.getElementById('promptInput');
const aspectRatioSelect = document.getElementById('aspectRatio');
const resolutionSelect = document.getElementById('resolution');
const modelSelect = document.getElementById('modelSelect');
const generateBtn = document.getElementById('generateBtn');
const btnText = document.getElementById('btnText');
const btnLoading = document.getElementById('btnLoading');
const historyList = document.getElementById('historyList');
const imageModal = document.getElementById('imageModal');
const modalOverlay = document.getElementById('modalOverlay');
const modalClose = document.getElementById('modalClose');
const modalImage = document.getElementById('modalImage');
const apiKeyInput = document.getElementById('apiKeyInput');

// Initialize
async function init() {
    await loadHistory();
    await loadAPIKey();
    setupEventListeners();
}

// Load API Key
async function loadAPIKey() {
    try {
        const key = await GetAPIKey();
        if (key) {
            apiKeyInput.value = key;
        }
    } catch (e) {
        console.error('Failed to load API key:', e);
    }
}

// Setup event listeners
function setupEventListeners() {
    // 点击上传
    uploadArea.addEventListener('click', (e) => {
        // 如果点击的是删除按钮，不触发上传
        if (e.target.closest('.gallery-item-remove') || e.target.closest('.remove-btn')) {
            return;
        }

        // 如果点击的是已上传的图片（非添加按钮），不触发上传
        if (e.target.closest('.gallery-item')) {
            return;
        }

        // 其他区域（空白处、占位符、添加按钮）触发上传
        fileInput.click();
    });

    fileInput.addEventListener('change', handleFileSelect);

    // 拖拽上传
    uploadArea.addEventListener('dragover', (e) => {
        e.preventDefault();
        uploadArea.classList.add('drag-over');
    });

    uploadArea.addEventListener('dragleave', () => {
        uploadArea.classList.remove('drag-over');
    });

    uploadArea.addEventListener('drop', (e) => {
        e.preventDefault();
        uploadArea.classList.remove('drag-over');
        const files = Array.from(e.dataTransfer.files);
        handleFiles(files);
    });

    // 模态框关闭
    modalClose.addEventListener('click', closeModal);
    modalOverlay.addEventListener('click', closeModal);

    // API Key 保存
    apiKeyInput.addEventListener('change', async (e) => {
        try {
            await SaveAPIKey(e.target.value.trim());
            showToast('设置已保存', 'API 令牌已更新', 'success');
        } catch (error) {
            console.error('保存 API Key 失败:', error);
            showToast('保存失败', '无法保存 API 令牌', 'error');
        }
    });

    // 密码显示切换
    const togglePassword = document.getElementById('togglePassword');
    if (togglePassword) {
        togglePassword.addEventListener('click', () => {
            const type = apiKeyInput.getAttribute('type') === 'password' ? 'text' : 'password';
            apiKeyInput.setAttribute('type', type);
            
            // 切换图标
            if (type === 'text') {
                togglePassword.innerHTML = `
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px;">
                        <path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19m-6.72-1.07a3 3 0 1 1-4.24-4.24"></path>
                        <line x1="1" y1="1" x2="23" y2="23"></line>
                    </svg>
                `;
            } else {
                togglePassword.innerHTML = `
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px;">
                        <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path>
                        <circle cx="12" cy="12" r="3"></circle>
                    </svg>
                `;
            }
        });
    }
}

// 处理文件选择
function handleFileSelect(e) {
    const files = Array.from(e.target.files);
    handleFiles(files);
    // 清空 input，允许重复选择同一文件
    fileInput.value = '';
}

// 处理多个文件
async function handleFiles(files) {
    const imageFiles = files.filter(f => f.type.startsWith('image/'));
    if (imageFiles.length === 0) {
        showToast('上传提示', '请上传图片文件', 'warning');
        return;
    }

    for (const file of imageFiles) {
        await handleFile(file);
    }
}

// 处理单个文件
async function handleFile(file) {
    if (!file.type.startsWith('image/')) {
        return;
    }

    try {
        const reader = new FileReader();
        reader.onload = async (e) => {
            const base64 = e.target.result;
            
            // 调用 Go 保存图片
            const imagePath = await UploadImage(base64);
            currentReferenceImages.push({
                path: imagePath,
                preview: base64
            });

            // 更新画廊显示
            updateGallery();
        };
        reader.readAsDataURL(file);
    } catch (error) {
        console.error('上传图片失败:', error);
        alert('上传图片失败');
    }
}

// 更新画廊显示
function updateGallery() {
    if (currentReferenceImages.length === 0) {
        uploadPlaceholder.style.display = 'block';
        uploadGallery.style.display = 'none';
        return;
    }

    uploadPlaceholder.style.display = 'none';
    uploadGallery.style.display = 'grid';
    // Ensure it's visible even if CSS rules have specificity issues
    uploadGallery.style.visibility = 'visible';
    uploadGallery.style.opacity = '1';

    uploadGallery.innerHTML = currentReferenceImages.map((item, index) => `
        <div class="gallery-item">
            <img src="${item.preview}" alt="参考图 ${index + 1}">
            <button class="gallery-item-remove" onclick="removeImage(${index})">×</button>
        </div>
    `).join('') + `
        <div class="gallery-add-more">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <line x1="12" y1="5" x2="12" y2="19"></line>
                <line x1="5" y1="12" x2="19" y2="12"></line>
            </svg>
        </div>
    `;
}

// 删除指定图片
window.removeImage = function(index) {
    currentReferenceImages.splice(index, 1);
    updateGallery();
};

// 清除所有上传的图片
function clearUploadedImages() {
    currentReferenceImages = [];
    updateGallery();
    fileInput.value = '';
}

// 生成按钮点击
generateBtn.addEventListener('click', handleGenerate);

// 生成图片
async function handleGenerate() {
    const prompt = promptInput.value.trim();
    
    if (!prompt) {
        alert('请输入提示词');
        return;
    }

    // 显示加载状态
    generateBtn.disabled = true;
    btnText.style.display = 'none';
    btnLoading.style.display = 'inline';

    try {
        const params = {
            prompt: prompt,
            model: modelSelect.value,
            referenceImages: currentReferenceImages.map(item => item.path), // 提取路径
            aspectRatio: aspectRatioSelect.value,
            resolution: resolutionSelect.value
        };

        // 调用 Go 生成图片（当前是 Mock）
        const result = await GenerateImage(JSON.stringify(params));
        const data = JSON.parse(result);

        // 添加到历史记录
        await addToHistory(data);
        await loadHistory();

        showToast('生成成功', '图片已保存至历史记录', 'success');
    } catch (error) {
        console.error('生成失败:', error);
        // 如果错误信息包含额度已用尽，显示友好提示
        const errorStr = String(error);
        if (errorStr.includes('额度已用尽')) {
            showToast('⚠️ API 额度已用尽', '您的 apimart.ai 令牌额度已耗尽，请进入官网充值或更换新的 API 令牌。', 'warning');
        } else {
            showToast('生成失败', errorStr, 'error');
        }
    } finally {
        generateBtn.disabled = false;
        btnText.style.display = 'inline';
        btnLoading.style.display = 'none';
    }
}

// 加载历史记录
async function loadHistory() {
    try {
        const result = await GetHistory();
        historyData = JSON.parse(result);
        renderHistory();
    } catch (error) {
        console.error('加载历史记录失败:', error);
        historyData = [];
        renderHistory();
    }
}

// 渲染历史记录
function renderHistory() {
    if (historyData.length === 0) {
        historyList.innerHTML = '<div class="empty-state">未发现本地素材记录。</div>';
        return;
    }

    historyList.innerHTML = historyData.map((item, index) => {
        const time = new Date(item.timestamp).toLocaleString('zh-CN');
        const refImages = item.referenceImages || (item.referenceImage ? [item.referenceImage] : []);
        
        return `
            <div class="history-item">
                <div class="history-header">
                    <span class="history-time">${time}</span>
                    <span class="history-status">${item.status === 'completed' ? '已合成' : '处理中'}</span>
                </div>
                
                <div class="history-output">
                    ${item.outputImages && item.outputImages.length > 0 ? 
                        `<img class="history-image out-img lazy-load" data-path="${item.outputImages[0]}" src="" onclick="openModal(this.src)" alt="输出">` : 
                        '<div class="no-output">正在初始化馈送...</div>'}
                </div>
                
                ${refImages.length > 0 ? `
                <div class="history-refs">
                    ${refImages.map(img => `<img class="history-image ref-img lazy-load" data-path="${img}" src="" alt="参考图">`).join('')}
                </div>
                ` : ''}

                <div class="history-prompt">${item.prompt}</div>
                
                <div class="history-actions">
                    <button class="history-btn" onclick="editHistoryItem(${index})">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:14px;height:14px;"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"></path></svg>
                        编辑
                    </button>
                    <button class="history-btn" onclick="regenerateHistoryItem(${index})">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:14px;height:14px;"><polyline points="23 4 23 10 17 10"></polyline><polyline points="1 20 1 14 7 14"></polyline><path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path></svg>
                        重试
                    </button>
                    <button class="history-btn download" data-index="${index}">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:14px;height:14px;"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path><polyline points="7 10 12 15 17 10"></polyline><line x1="12" y1="15" x2="12" y2="3"></line></svg>
                        保存
                    </button>
                    <button class="history-btn delete" data-id="${item.id}">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:14px;height:14px;"><polyline points="3 6 5 6 21 6"></polyline><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path><line x1="10" y1="11" x2="10" y2="17"></line><line x1="14" y1="11" x2="14" y2="17"></line></svg>
                        删除
                    </button>
                </div>
            </div>
        `;
    }).join('');

    loadHistoryImages();
}

// 绑定历史记录列表点击事件 (事件委托)
historyList.addEventListener('click', async (e) => {
    // 处理删除按钮
    const deleteBtn = e.target.closest('.history-btn.delete');
    if (deleteBtn) {
        const id = deleteBtn.dataset.id;
        if (id) {
            await deleteHistoryItem(id);
        }
        return;
    }

    // 处理下载按钮
    const downloadBtn = e.target.closest('.history-btn.download');
    if (downloadBtn) {
        const index = downloadBtn.dataset.index;
        if (index !== undefined) {
            await downloadItemImage(index);
        }
        return;
    }

    // 处理打开文件夹按钮
    const openFolderBtn = e.target.closest('.history-btn.open-folder');
    if (openFolderBtn) {
        const index = openFolderBtn.dataset.index;
        if (index !== undefined) {
            const item = historyData[index];
            if (item && item.outputImages && item.outputImages.length > 0) {
                await OpenFolder(item.outputImages[0]);
            }
        }
        return;
    }

    // 处理查看图片按钮
    const openImageBtn = e.target.closest('.history-btn.open-image');
    if (openImageBtn) {
        const index = openImageBtn.dataset.index;
        if (index !== undefined) {
            const item = historyData[index];
            if (item && item.outputImages && item.outputImages.length > 0) {
                await OpenImage(item.outputImages[0]);
            }
        }
        return;
    }
});

// 加载历史记录图片
async function loadHistoryImages() {
    const images = document.querySelectorAll('.history-image.lazy-load');
    console.log('Core: Loading creative assets:', images.length);
    
    for (const img of images) {
        const path = img.dataset.path;
        if (path && (!img.getAttribute('src') || img.getAttribute('src') === '')) {
            try {
                const base64 = await GetImage(path);
                if (base64) {
                    img.src = base64;
                    img.classList.remove('lazy-load');
                    img.onclick = function() { openModal(base64) };
                }
            } catch (e) {
                console.error('Core: Asset load failed:', path, e);
            }
        }
    }
}

// 添加到历史记录
async function addToHistory(data) {
    await SaveHistory(JSON.stringify(data));
}

// 重新编辑
window.editHistoryItem = function(index) {
    const item = historyData[index];
    
    // 回填数据
    promptInput.value = item.prompt;
    
    if (item.aspectRatio) {
        aspectRatioSelect.value = item.aspectRatio;
    }
    if (item.resolution) {
        resolutionSelect.value = item.resolution;
    }
    if (item.model) {
        modelSelect.value = item.model;
    }
    
    // 加载参考图（支持新旧格式）
    const refImages = item.referenceImages || (item.referenceImage ? [item.referenceImage] : []);
    
    // 异步加载图片预览
    currentReferenceImages = [];
    updateGallery(); // 先清空或显示加载中
    
    Promise.all(refImages.map(async path => {
        try {
            const base64 = await GetImage(path);
            return { path, preview: base64 };
        } catch (e) {
            console.error('Failed to load image for edit:', path);
            return null;
        }
    })).then(images => {
        currentReferenceImages = images.filter(i => i !== null);
        updateGallery();
    });
    
    // 滚动到顶部
    window.scrollTo({ top: 0, behavior: 'smooth' });
};

// 再次生成
window.regenerateHistoryItem = async function(index) {
    const item = historyData[index];
    
    generateBtn.disabled = true;
    btnText.style.display = 'none';
    btnLoading.style.display = 'inline';

    try {
        const refImages = item.referenceImages || (item.referenceImage ? [item.referenceImage] : []);
        
        const params = {
            prompt: item.prompt,
            model: item.model || 'gemini-3-pro-image-preview',
            referenceImages: refImages,
            aspectRatio: item.aspectRatio || '1:1',
            resolution: item.resolution || '1K'
        };

        const result = await GenerateImage(JSON.stringify(params));
        const data = JSON.parse(result);

        await addToHistory(data);
        await loadHistory();

        showToast('生成成功', '已重新生成图片', 'success');
    } catch (error) {
        console.error('生成失败:', error);
        const errorStr = String(error);
        if (errorStr.includes('额度已用尽')) {
            showToast('⚠️ API 额度已用尽', '您的 apimart.ai 令牌额度已耗尽，请进入官网充值或更换新的 API 令牌。', 'warning');
        } else {
            showToast('生成失败', errorStr, 'error');
        }
    } finally {
        generateBtn.disabled = false;
        btnText.style.display = 'inline';
        btnLoading.style.display = 'none';
    }
};

// 删除历史记录
async function deleteHistoryItem(id) {
    console.log('Core: Attempting to delete history item with ID:', id);
    // 暂时移除 confirm，确保流程不会被阻塞
    try {
        await DeleteHistoryItem(id);
        console.log('Core: Delete successful on backend, reloading history');
        showToast('已删除', '历史记录项已移除', 'success');
        await loadHistory();
    } catch (error) {
        console.error('Core: Delete failed:', error);
        showToast('删除失败', String(error), 'error');
    }
}

// 下载图片功能
window.downloadItemImage = async function(index) {
    console.log('Core: Attempting download for index:', index);
    const item = historyData[index];
    if (!item) {
        console.error('Core: No item found at index:', index);
        return;
    }

    if (!item.outputImages || item.outputImages.length === 0) {
        showToast('下载失败', '没有可下载的图片', 'error');
        return;
    }

    try {
        const path = item.outputImages[0];
        console.log('Core: Requesting native save for path:', path);
        
        // 调用 Go 的原生保存对话框
        await SaveImage(path);
        
        showToast('保存完成', '图片已成功保存到您选择的位置', 'success');
    } catch (error) {
        console.error('Core: Native save failed:', error);
        if (error !== 'user cancelled') {
            showToast('保存失败', String(error), 'error');
        }
    }
};

// 导出到全局给旧代码可能调用
window.deleteHistoryItem = deleteHistoryItem;

// 打开模态框
window.openModal = function(imageSrc) {
    if (!imageSrc) return;
    modalImage.src = imageSrc;
    imageModal.style.display = 'flex';
};

// 关闭模态框
window.closeModal = function() {
    imageModal.style.display = 'none';
    modalImage.src = '';
};

// 点击遮罩层关闭
imageModal.addEventListener('click', (e) => {
    if (e.target === imageModal || e.target.id === 'modalOverlay') {
        closeModal();
    }
});

// 点击关闭按钮
if (document.getElementById('modalClose')) {
    document.getElementById('modalClose').addEventListener('click', closeModal);
}

// 初始化应用
init();
