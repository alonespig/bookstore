// 将 GitHub 仓库页面地址转换为可直链的 raw 链接
export function normalizeImageUrl(url) {
  if (!url) return url;
  try {
    const u = new URL(url);
    // 处理 github.com/{user}/{repo}/blob/{branch}/path 形式
    if (u.hostname === 'github.com') {
      const parts = u.pathname.split('/').filter(Boolean);
      // [user, repo, 'blob', branch, ...path]
      const blobIdx = parts.indexOf('blob');
      if (blobIdx >= 0 && parts.length > blobIdx + 1) {
        const user = parts[0];
        const repo = parts[1];
        const branch = parts[blobIdx + 1];
        const rest = parts.slice(blobIdx + 2).join('/');
        return `https://raw.githubusercontent.com/${user}/${repo}/${branch}/${rest}`;
      }
      // 兜底：添加 raw=1 也可直链
      if (!u.searchParams.has('raw')) {
        u.searchParams.set('raw', '1');
        return u.toString();
      }
    }
  } catch (_) {
    // ignore
  }
  return url;
}

export const PLACEHOLDER_160 = 'https://placehold.co/160x200?text=Book';
export const PLACEHOLDER_320 = 'https://placehold.co/320x420?text=Book';


