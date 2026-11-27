// ==========================================================================
// ASCII ART GENERATOR - FRONTEND LOGIC
// ==========================================================================

document.addEventListener('DOMContentLoaded', () => {
  // Navigation Tabs
  const navTabs = document.querySelectorAll('.nav-tab');
  const tabPanels = document.querySelectorAll('.tab-panel');

  navTabs.forEach(tab => {
    tab.addEventListener('click', () => {
      const targetId = tab.dataset.tab;
      
      navTabs.forEach(t => {
        t.classList.remove('active');
        t.setAttribute('aria-selected', 'false');
      });
      tabPanels.forEach(p => p.classList.remove('active'));

      tab.classList.add('active');
      tab.setAttribute('aria-selected', 'true');
      const targetPanel = document.getElementById(targetId);
      if (targetPanel) {
        targetPanel.classList.add('active');
      }
    });
  });

  // ==========================================================================
  // TAB 1: IMAGE TO ASCII
  // ==========================================================================

  const dropzone = document.getElementById('dropzone');
  const imageInput = document.getElementById('imageInput');
  const dropzoneContent = document.getElementById('dropzoneContent');
  const dropzonePreview = document.getElementById('dropzonePreview');
  const previewThumbnail = document.getElementById('previewThumbnail');
  const previewName = document.getElementById('previewName');
  const previewDim = document.getElementById('previewDim');
  const removeFileBtn = document.getElementById('removeFileBtn');
  const loadSampleBtn = document.getElementById('loadSampleBtn');

  const widthRange = document.getElementById('widthRange');
  const widthInput = document.getElementById('widthInput');
  const presetButtons = document.querySelectorAll('.btn-preset');
  const invertColors = document.getElementById('invertColors');
  const generateBtn = document.getElementById('generateBtn');

  const emptyState = document.getElementById('emptyState');
  const loadingState = document.getElementById('loadingState');
  const asciiContainer = document.getElementById('asciiContainer');
  const asciiOutput = document.getElementById('asciiOutput');
  const artViewport = document.getElementById('artViewport');

  const statDims = document.getElementById('statDims');
  const statChars = document.getElementById('statChars');
  const statTime = document.getElementById('statTime');

  const fontFitBtn = document.getElementById('fontFitBtn');
  const fontDecBtn = document.getElementById('fontDecBtn');
  const fontResetBtn = document.getElementById('fontResetBtn');
  const fontIncBtn = document.getElementById('fontIncBtn');
  const themeWhiteBtn = document.getElementById('themeWhiteBtn');
  const themeDarkBtn = document.getElementById('themeDarkBtn');

  const copyBtn = document.getElementById('copyBtn');
  const downloadTxtBtn = document.getElementById('downloadTxtBtn');
  const downloadImgBtn = document.getElementById('downloadImgBtn');

  let currentFile = null;
  let currentASCII = '';
  let currentZoom = 1.0;
  let isFitMode = true; // Auto-fit to viewport width by default
  let widthDebounceTimer = null;

  // Fit ASCII art cleanly into current browser/viewport width using CSS transform scale
  function fitToViewport() {
    if (!currentASCII || !asciiOutput || !asciiContainer || asciiContainer.classList.contains('hidden')) return;

    // Reset transform to measure natural rendered dimensions
    asciiOutput.style.transform = 'none';
    asciiOutput.style.fontSize = '7px';
    asciiOutput.style.lineHeight = '1.05';

    // Measure natural dimensions
    const naturalWidth = asciiOutput.scrollWidth;
    const naturalHeight = asciiOutput.scrollHeight;

    if (naturalWidth <= 0) return;

    // Available width inside viewport minus padding
    const availableWidth = Math.max(100, artViewport.clientWidth - 40);

    let scale = 1.0;
    if (naturalWidth > availableWidth) {
      scale = availableWidth / naturalWidth;
    }

    currentZoom = scale;
    applyScale(scale, naturalWidth, naturalHeight);
  }

  function applyScale(scale, natW, natH) {
    if (!natW) natW = asciiOutput.scrollWidth;
    if (!natH) natH = asciiOutput.scrollHeight;

    asciiOutput.style.transform = `scale(${scale})`;
    asciiOutput.style.transformOrigin = 'top left';

    // Scale wrapper container so layout and scrolling match exact visual dimensions
    asciiContainer.style.width = `${natW * scale}px`;
    asciiContainer.style.height = `${natH * scale}px`;

    fontResetBtn.textContent = `${Math.round(scale * 100)}%`;
  }

  // Observe container resizing (window resize or layout changes)
  if (window.ResizeObserver) {
    const ro = new ResizeObserver(() => {
      if (isFitMode && currentASCII) {
        fitToViewport();
      }
    });
    ro.observe(artViewport);
  } else {
    window.addEventListener('resize', () => {
      if (isFitMode && currentASCII) {
        fitToViewport();
      }
    });
  }

  // Width Slider & Input Handling (Up to 2500)
  function setWidthValue(val) {
    val = parseInt(val) || 100;
    if (val < 20) val = 20;
    if (val > 2500) val = 2500;
    widthRange.value = val;
    if (widthInput) widthInput.value = val;

    // If ASCII art is already active and we have an image, auto-regenerate on width change
    if (currentFile && asciiContainer && !asciiContainer.classList.contains('hidden')) {
      if (widthDebounceTimer) clearTimeout(widthDebounceTimer);
      widthDebounceTimer = setTimeout(() => {
        generateASCII(true);
      }, 260);
    }
  }

  widthRange.addEventListener('input', (e) => {
    setWidthValue(e.target.value);
  });

  if (widthInput) {
    widthInput.addEventListener('input', (e) => {
      const v = parseInt(e.target.value);
      if (!isNaN(v)) {
        widthRange.value = Math.min(2500, Math.max(20, v));
      }
    });
    widthInput.addEventListener('blur', (e) => {
      setWidthValue(e.target.value);
    });
  }

  presetButtons.forEach(btn => {
    btn.addEventListener('click', () => {
      setWidthValue(btn.dataset.width);
    });
  });

  // File Upload & Drag-and-Drop
  ['dragenter', 'dragover'].forEach(name => {
    dropzone.addEventListener(name, (e) => {
      e.preventDefault();
      e.stopPropagation();
      dropzone.classList.add('dragover');
    });
  });

  ['dragleave', 'drop'].forEach(name => {
    dropzone.addEventListener(name, (e) => {
      e.preventDefault();
      e.stopPropagation();
      dropzone.classList.remove('dragover');
    });
  });

  dropzone.addEventListener('drop', (e) => {
    const files = e.dataTransfer.files;
    if (files && files.length > 0) {
      handleSelectedFile(files[0]);
    }
  });

  imageInput.addEventListener('change', (e) => {
    if (e.target.files && e.target.files.length > 0) {
      handleSelectedFile(e.target.files[0]);
    }
  });

  function handleSelectedFile(file) {
    if (!file.type.startsWith('image/')) {
      showToast('Please upload an image file (PNG, JPG, WEBP, GIF)');
      return;
    }

    currentFile = file;
    previewName.textContent = file.name;

    const reader = new FileReader();
    reader.onload = (e) => {
      previewThumbnail.src = e.target.result;
      const img = new Image();
      img.onload = () => {
        previewDim.textContent = `${img.width} × ${img.height} px`;
      };
      img.src = e.target.result;

      dropzoneContent.classList.add('hidden');
      dropzonePreview.classList.remove('hidden');
      generateBtn.disabled = false;
    };
    reader.readAsDataURL(file);
  }

  removeFileBtn.addEventListener('click', (e) => {
    e.stopPropagation();
    currentFile = null;
    imageInput.value = '';
    previewThumbnail.src = '';
    dropzonePreview.classList.add('hidden');
    dropzoneContent.classList.remove('hidden');
    generateBtn.disabled = true;
    currentASCII = '';
    if (asciiContainer) asciiContainer.classList.add('hidden');
    emptyState.classList.remove('hidden');
  });

  // Try Sample Button
  loadSampleBtn.addEventListener('click', async () => {
    emptyState.classList.add('hidden');
    loadingState.classList.remove('hidden');
    if (asciiContainer) asciiContainer.classList.add('hidden');
    asciiOutput.classList.add('hidden');
    generateBtn.disabled = true;

    try {
      // Load sample image as real File object so user can test all widths (80, 500, 1200, 2500)
      const res = await fetch('/api/sample-image');
      if (!res.ok) throw new Error('Failed to load sample image');
      const blob = await res.blob();
      const file = new File([blob], 'sample.PNG', { type: 'image/png' });
      handleSelectedFile(file);
      await generateASCII(false);
      showToast('Sample image loaded!');
    } catch (err) {
      // Fallback
      try {
        const widthVal = widthRange.value || 100;
        const res2 = await fetch(`/api/sample?width=${widthVal}`);
        if (!res2.ok) throw new Error('Failed to load sample');
        const data = await res2.json();
        displayASCIIResult(data.ascii, data.width || widthVal, data.height || 45, 'Sample Demo');
        showToast('Sample image loaded!');
      } catch (e) {
        showToast('Error loading sample: ' + e.message);
        emptyState.classList.remove('hidden');
      }
    } finally {
      loadingState.classList.add('hidden');
      generateBtn.disabled = false;
    }
  });

  // Generate ASCII Art
  async function generateASCII(silent = false) {
    if (!currentFile) return;

    if (!silent) {
      emptyState.classList.add('hidden');
      loadingState.classList.remove('hidden');
      if (asciiContainer) asciiContainer.classList.add('hidden');
      asciiOutput.classList.add('hidden');
      generateBtn.disabled = true;
    }

    const formData = new FormData();
    formData.append('image', currentFile);
    formData.append('width', widthRange.value);
    
    const selectedMode = document.querySelector('input[name="convertMode"]:checked').value;
    formData.append('mode', selectedMode);
    formData.append('invert', invertColors.checked ? 'true' : 'false');

    try {
      const res = await fetch('/api/convert', {
        method: 'POST',
        body: formData,
      });

      if (!res.ok) {
        const errorText = await res.text();
        throw new Error(errorText || 'Conversion failed');
      }

      const data = await res.json();
      displayASCIIResult(data.ascii, data.width, data.height, data.processing_time);
      if (!silent) {
        showToast('ASCII Art generated successfully!');
      }
    } catch (err) {
      showToast('Error: ' + err.message);
      emptyState.classList.remove('hidden');
    } finally {
      loadingState.classList.add('hidden');
      generateBtn.disabled = false;
    }
  }

  generateBtn.addEventListener('click', () => generateASCII(false));

  function displayASCIIResult(asciiText, width, height, timeTaken) {
    currentASCII = asciiText;
    asciiOutput.textContent = asciiText;
    if (asciiContainer) asciiContainer.classList.remove('hidden');
    asciiOutput.classList.remove('hidden');

    // Automatically fit output to browser's current width
    if (isFitMode) {
      fitToViewport();
    } else {
      applyScale(currentZoom);
    }

    // Stats
    const lines = asciiText.trim().split('\n');
    const firstLineLen = lines[0] ? lines[0].length : width;
    statDims.textContent = `${firstLineLen} × ${lines.length} chars`;
    statChars.textContent = `${asciiText.length.toLocaleString()} chars`;
    statTime.textContent = timeTaken || 'ok';
  }

  // Zoom & Scale Controls
  fontFitBtn.addEventListener('click', () => {
    isFitMode = true;
    fontFitBtn.classList.add('active');
    fitToViewport();
    showToast('Fitted to browser width');
  });

  fontDecBtn.addEventListener('click', () => {
    isFitMode = false;
    fontFitBtn.classList.remove('active');
    currentZoom = Math.max(0.01, +(currentZoom * 0.8).toFixed(4));
    applyScale(currentZoom);
  });

  fontIncBtn.addEventListener('click', () => {
    isFitMode = false;
    fontFitBtn.classList.remove('active');
    currentZoom = Math.min(6.0, +(currentZoom * 1.25).toFixed(4));
    applyScale(currentZoom);
  });

  fontResetBtn.addEventListener('click', () => {
    isFitMode = false;
    fontFitBtn.classList.remove('active');
    currentZoom = 1.0;
    applyScale(1.0);
  });

  // Themes
  themeWhiteBtn.addEventListener('click', () => {
    artViewport.classList.remove('theme-dark');
    artViewport.classList.add('theme-light');
    themeWhiteBtn.classList.add('active');
    themeDarkBtn.classList.remove('active');
  });

  themeDarkBtn.addEventListener('click', () => {
    artViewport.classList.remove('theme-light');
    artViewport.classList.add('theme-dark');
    themeDarkBtn.classList.add('active');
    themeWhiteBtn.classList.remove('active');
  });

  // Copy to Clipboard
  copyBtn.addEventListener('click', async () => {
    if (!currentASCII) {
      showToast('No ASCII art to copy!');
      return;
    }
    try {
      await navigator.clipboard.writeText(currentASCII);
      showToast('Copied to clipboard!');
    } catch {
      // Fallback
      const textarea = document.createElement('textarea');
      textarea.value = currentASCII;
      document.body.appendChild(textarea);
      textarea.select();
      document.execCommand('copy');
      document.body.removeChild(textarea);
      showToast('Copied to clipboard!');
    }
  });

  // Download .TXT
  downloadTxtBtn.addEventListener('click', () => {
    if (!currentASCII) {
      showToast('No ASCII art to download!');
      return;
    }
    const blob = new Blob([currentASCII], { type: 'text/plain;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = 'ascii-art.txt';
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
    showToast('Downloaded ascii-art.txt');
  });

  // Download .PNG Image
  downloadImgBtn.addEventListener('click', async () => {
    if (!currentASCII) {
      showToast('No ASCII art to render!');
      return;
    }

    showToast('Rendering ASCII art into PNG image...');
    try {
      const res = await fetch('/api/ascii-to-image', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ascii: currentASCII, format: 'png' }),
      });

      if (!res.ok) throw new Error('Failed to render image');

      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'ascii-art.png';
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      URL.revokeObjectURL(url);
      showToast('Downloaded ascii-art.png');
    } catch (err) {
      showToast('Error rendering image: ' + err.message);
    }
  });

  // ==========================================================================
  // TAB 2: ASCII TO IMAGE (REVERSE)
  // ==========================================================================

  const asciiTextInput = document.getElementById('asciiTextInput');
  const asciiFileInput = document.getElementById('asciiFileInput');
  const renderFormatSelect = document.getElementById('renderFormatSelect');
  const renderImageBtn = document.getElementById('renderImageBtn');
  const renderEmptyState = document.getElementById('renderEmptyState');
  const renderLoadingState = document.getElementById('renderLoadingState');
  const renderedImgResult = document.getElementById('renderedImgResult');
  const downloadRenderedLink = document.getElementById('downloadRenderedLink');

  // File upload for txt
  asciiFileInput.addEventListener('change', (e) => {
    const file = e.target.files[0];
    if (!file) return;

    const reader = new FileReader();
    reader.onload = (evt) => {
      asciiTextInput.value = evt.target.result;
      showToast(`Loaded ${file.name}`);
    };
    reader.readAsText(file);
  });

  // Render Image Button
  renderImageBtn.addEventListener('click', async () => {
    const text = asciiTextInput.value;
    if (!text.trim()) {
      showToast('Please enter or upload ASCII text first!');
      return;
    }

    renderEmptyState.classList.add('hidden');
    renderLoadingState.classList.remove('hidden');
    renderedImgResult.classList.add('hidden');
    downloadRenderedLink.classList.add('hidden');

    const format = renderFormatSelect.value;

    try {
      const res = await fetch('/api/ascii-to-image', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ascii: text, format: format }),
      });

      if (!res.ok) {
        const errorText = await res.text();
        throw new Error(errorText || 'Rendering failed');
      }

      const blob = await res.blob();
      const imgUrl = URL.createObjectURL(blob);

      renderedImgResult.src = imgUrl;
      renderedImgResult.classList.remove('hidden');

      const ext = format === 'jpeg' ? 'jpg' : 'png';
      downloadRenderedLink.href = imgUrl;
      downloadRenderedLink.download = `rendered-ascii.${ext}`;
      downloadRenderedLink.classList.remove('hidden');

      showToast(`Rendered successfully as ${format.toUpperCase()}!`);
    } catch (err) {
      showToast('Error: ' + err.message);
      renderEmptyState.classList.remove('hidden');
    } finally {
      renderLoadingState.classList.add('hidden');
    }
  });

  // ==========================================================================
  // TOAST HELPER
  // ==========================================================================
  const toast = document.getElementById('toast');
  const toastMsg = document.getElementById('toastMsg');
  let toastTimer = null;

  function showToast(message) {
    if (toastTimer) clearTimeout(toastTimer);
    toastMsg.textContent = message;
    toast.classList.remove('hidden');

    toastTimer = setTimeout(() => {
      toast.classList.add('hidden');
    }, 2800);
  }
});
