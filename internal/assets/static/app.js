// APKeiz — Cyberpunk Frontend Application Controller

document.addEventListener('DOMContentLoaded', () => {
    // State
    let currentMode = 'url'; // 'url', 'html', 'upload'
    let iconBase64 = '';
    let uploadedFiles = {}; // filename -> base64
    let activeEventSource = null;

    // Elements
    const tabs = document.querySelectorAll('.cyber-tab');
    const tabContents = document.querySelectorAll('.tab-content');
    const previewIframe = document.getElementById('previewIframe');
    const btnRefreshPreview = document.getElementById('btnRefreshPreview');
    const themeColorPicker = document.getElementById('themeColorPicker');
    const themeColorInput = document.getElementById('themeColor');
    const iconInput = document.getElementById('iconInput');
    const iconPreview = document.getElementById('iconPreview');
    const btnBuild = document.getElementById('btnBuild');
    const terminalBody = document.getElementById('terminalBody');
    const terminalStatusBadge = document.getElementById('terminalStatusBadge');
    const terminalFooter = document.getElementById('terminalFooter');
    const btnDownloadApk = document.getElementById('btnDownloadApk');
    const hudBuildMode = document.getElementById('hudBuildMode');

    // Tab Switching
    tabs.forEach(tab => {
        tab.addEventListener('click', () => {
            tabs.forEach(t => t.classList.remove('active'));
            tabContents.forEach(c => c.classList.remove('active'));
            tab.classList.add('active');
            currentMode = tab.dataset.tab;
            document.getElementById(`tab-${currentMode}`).classList.add('active');
            updatePreview();
        });
    });

    // Theme Color Sync
    themeColorPicker.addEventListener('input', (e) => {
        themeColorInput.value = e.target.value;
    });
    themeColorInput.addEventListener('input', (e) => {
        if (/^#[0-9A-F]{6}$/i.test(e.target.value)) {
            themeColorPicker.value = e.target.value;
        }
    });

    // Radio Build Mode Sync
    document.querySelectorAll('input[name="buildModeRadio"]').forEach(radio => {
        radio.addEventListener('change', (e) => {
            if (e.target.value === 'release') {
                hudBuildMode.textContent = 'PLAY_STORE_AAB';
            } else {
                hudBuildMode.textContent = 'DEBUG_APK';
            }
        });
    });

    // Icon Upload Handler
    iconInput.addEventListener('change', (e) => {
        const file = e.target.files[0];
        if (file) {
            const reader = new FileReader();
            reader.onload = (ev) => {
                const dataUrl = ev.target.result;
                iconPreview.src = dataUrl;
                iconBase64 = dataUrl.split(',')[1];
            };
            reader.readAsDataURL(file);
        }
    });

    // Bundle Upload Dropzone
    const dropzone = document.getElementById('dropzone');
    const fileInput = document.getElementById('fileInput');
    const uploadedFileList = document.getElementById('uploadedFileList');

    ['dragenter', 'dragover'].forEach(name => {
        dropzone.addEventListener(name, (e) => { e.preventDefault(); dropzone.classList.add('dragover'); });
    });
    ['dragleave', 'drop'].forEach(name => {
        dropzone.addEventListener(name, (e) => { e.preventDefault(); dropzone.classList.remove('dragover'); });
    });

    dropzone.addEventListener('drop', (e) => {
        handleFiles(e.dataTransfer.files);
    });
    fileInput.addEventListener('change', (e) => {
        handleFiles(e.target.files);
    });

    function handleFiles(files) {
        Array.from(files).forEach(file => {
            const reader = new FileReader();
            reader.onload = (ev) => {
                const b64 = ev.target.result.split(',')[1];
                uploadedFiles[file.name] = b64;
                renderFileList();
            };
            reader.readAsDataURL(file);
        });
    }

    function renderFileList() {
        uploadedFileList.innerHTML = '';
        Object.keys(uploadedFiles).forEach(name => {
            const item = document.createElement('div');
            item.className = 'file-item';
            item.style.cssText = 'display:flex;justify-content:space-between;padding:4px 8px;font-size:11px;background:#03040a;border:1px solid rgba(0,240,255,0.2);margin-top:4px;border-radius:4px;color:#00f0ff;';
            item.innerHTML = `<span>📄 ${name}</span><span style="color:#ef4444;cursor:pointer;">✕</span>`;
            item.querySelector('span:last-child').addEventListener('click', () => {
                delete uploadedFiles[name];
                renderFileList();
            });
            uploadedFileList.appendChild(item);
        });
    }

    // Live Device Preview Update
    function updatePreview() {
        if (currentMode === 'url') {
            let url = document.getElementById('inputUrl').value.trim();
            if (url && !url.startsWith('http://') && !url.startsWith('https://')) {
                url = 'https://' + url;
            }
            previewIframe.removeAttribute('srcdoc');
            previewIframe.src = url || 'about:blank';
        } else if (currentMode === 'html') {
            previewIframe.removeAttribute('src');
            const html = document.getElementById('inputHtml').value;
            const css = document.getElementById('inputCss').value;
            const js = document.getElementById('inputJs').value;
            previewIframe.srcdoc = `<!DOCTYPE html><html><head><style>${css}</style></head><body>${html}<script>${js}<\/script></body></html>`;
        }
    }

    btnRefreshPreview.addEventListener('click', updatePreview);
    document.getElementById('inputUrl').addEventListener('change', updatePreview);

    // Initial Preview
    updatePreview();

    // Terminal Logging Helper
    function appendLog(text, type = 'normal') {
        const line = document.createElement('div');
        line.className = `terminal-line ${type}`;
        line.textContent = text;
        terminalBody.appendChild(line);
        terminalBody.scrollTop = terminalBody.scrollHeight;
    }

    function clearLog() {
        terminalBody.innerHTML = '';
    }

    // Build Trigger
    btnBuild.addEventListener('click', async () => {
        const appName = document.getElementById('appName').value.trim() || 'APKeiz App';
        const packageId = document.getElementById('packageId').value.trim() || 'com.apkeiz.app';
        const versionCode = parseInt(document.getElementById('versionCode').value) || 1;
        const versionName = document.getElementById('versionName').value.trim() || '1.0.0';
        const themeColor = document.getElementById('themeColor').value.trim() || '#0a0d1d';
        const isRelease = document.querySelector('input[name="buildModeRadio"]:checked').value === 'release';

        const payload = {
            appName,
            packageId,
            versionCode,
            versionName,
            mode: currentMode,
            url: document.getElementById('inputUrl').value.trim(),
            html: document.getElementById('inputHtml').value,
            css: document.getElementById('inputCss').value,
            js: document.getElementById('inputJs').value,
            assetFiles: uploadedFiles,
            icon: iconBase64,
            themeColor,
            transparentNav: document.getElementById('chkTransparentNav').checked,
            pullRefresh: document.getElementById('chkPullRefresh').checked,
            pinchZoom: document.getElementById('chkPinchZoom').checked,
            hideScrollbars: document.getElementById('chkHideScrollbars').checked,
            allowCleartext: document.getElementById('chkAllowCleartext').checked,
            blockAds: document.getElementById('chkBlockAds').checked,
            permCamera: document.getElementById('chkPermCamera').checked,
            permMic: document.getElementById('chkPermMic').checked,
            permNotification: document.getElementById('chkPermNotification').checked,
            permLocation: document.getElementById('chkPermLocation').checked,
            modeRelease: isRelease,
            webDebug: !isRelease
        };

        clearLog();
        terminalFooter.style.display = 'none';
        terminalStatusBadge.textContent = 'COMPILING';
        terminalStatusBadge.style.color = '#00f0ff';
        terminalStatusBadge.style.borderColor = '#00f0ff';
        btnBuild.disabled = true;
        btnBuild.style.opacity = '0.6';

        appendLog(`[START] Dispatching build request for [${appName}]...`, 'muted');

        try {
            const res = await fetch('/api/build', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            });

            if (!res.ok) {
                throw new Error(`Server returned HTTP ${res.status}`);
            }

            const data = await res.json();
            const buildId = data.id;
            appendLog(`[JOB] Build Task Queued with ID: ${buildId}`, 'muted');

            // Connect to Live SSE Log Stream
            if (activeEventSource) activeEventSource.close();
            activeEventSource = new EventSource(`/api/log/${buildId}`);

            activeEventSource.onmessage = (event) => {
                appendLog(event.data);
            };

            // Poll status
            const pollInterval = setInterval(async () => {
                try {
                    const statusRes = await fetch(`/api/status/${buildId}`);
                    const statusData = await statusRes.json();

                    if (statusData.status === 'success') {
                        clearInterval(pollInterval);
                        if (activeEventSource) activeEventSource.close();
                        terminalStatusBadge.textContent = 'Completed';
                        terminalStatusBadge.style.color = '#34d399';
                        terminalStatusBadge.style.borderColor = '#34d399';
                        appendLog(`[Success] APK built successfully!`, 'success');
                        btnDownloadApk.href = `/api/download/${buildId}`;
                        btnDownloadApk.innerHTML = `<svg class="dl-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path><polyline points="7 10 12 15 17 10"></polyline><line x1="12" y1="15" x2="12" y2="3"></line></svg><span>Download ${statusData.apkName}</span>`;
                        terminalFooter.style.display = 'block';
                        terminalFooter.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
                        btnBuild.disabled = false;
                        btnBuild.style.opacity = '1';
                    } else if (statusData.status === 'failed') {
                        clearInterval(pollInterval);
                        if (activeEventSource) activeEventSource.close();
                        terminalStatusBadge.textContent = 'Failed';
                        terminalStatusBadge.style.color = '#ef4444';
                        terminalStatusBadge.style.borderColor = '#ef4444';
                        appendLog(`[Error] Build failed: ${statusData.err || 'Unknown error'}`, 'error');
                        btnBuild.disabled = false;
                        btnBuild.style.opacity = '1';
                    }
                } catch(e) {
                    console.error("Polling error", e);
                }
            }, 1000);

        } catch(err) {
            appendLog(`[FATAL] Failed to send build request: ${err.message}`, 'error');
            terminalStatusBadge.textContent = 'ERROR';
            terminalStatusBadge.style.color = '#ef4444';
            btnBuild.disabled = false;
            btnBuild.style.opacity = '1';
        }
    });
});
