const API_BASE = (import.meta.env.VITE_API_URL || '').replace(/\/$/, '');

async function request(path, options = {}) {
  const headers = {
    ...(options.headers || {})
  };

  if (options.body && !headers['Content-Type']) {
    headers['Content-Type'] = 'application/json';
  }

  const response = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers
  });

  const rawText = await response.text();

  let data = null;

  try {
    data = rawText ? JSON.parse(rawText) : null;
  } catch {
    data = null;
  }

  if (!response.ok) {
    const message = data?.message || rawText || `Error HTTP ${response.status}`;
    throw new Error(message);
  }

  return data;
}

export function toStaticUrl(url) {
  if (!url) return '';

  if (url.startsWith('http://') || url.startsWith('https://')) {
    return url;
  }

  if (API_BASE) {
    return `${API_BASE}${url}`;
  }

  return url;
}

export async function getHealth() {
  return request('/api/health');
}

export async function getMounts() {
  return request('/api/mounts');
}

export async function getSession() {
  return request('/api/session');
}

export async function executeCommand(command, input = '') {
  return request('/api/execute', {
    method: 'POST',
    body: JSON.stringify({
      command,
      input
    })
  });
}

export async function listDirectory(id, path = '/') {
  const params = new URLSearchParams({
    id,
    path
  });

  return request(`/api/fs/list?${params.toString()}`);
}

export async function readFile(id, path) {
  const params = new URLSearchParams({
    id,
    path
  });

  return request(`/api/fs/file?${params.toString()}`);
}

export async function generateReport(name, id, pathFileLS = '') {
  const params = new URLSearchParams({
    id
  });

  if (pathFileLS.trim() !== '') {
    params.set('path_file_ls', pathFileLS.trim());
  }

  return request(`/api/reports/${name}?${params.toString()}`);
}

export async function getStaticText(url) {
  const finalUrl = toStaticUrl(url);
  const response = await fetch(finalUrl);

  if (!response.ok) {
    throw new Error(`No se pudo leer el archivo generado: ${response.status}`);
  }

  return response.text();
}