import type { AppProject } from '../types';

export function computeMonogram(name: string): string {
  const clean = (name || '')
    .replace(/^https?:\/\//i, '')
    .replace(/[^\p{L}\p{N}\s]+/gu, ' ')
    .trim();
  if (!clean) return 'AP';
  const words = clean.split(/\s+/).filter(Boolean);
  if (words.length >= 2) {
    const c1 = Array.from(words[0])[0] || '';
    const c2 = Array.from(words[1])[0] || '';
    return `${c1}${c2}`.toUpperCase() || 'AP';
  }
  const chars = Array.from(words[0] || 'AP');
  return chars.slice(0, 2).join('').toUpperCase() || 'AP';
}

export function isRawHostAppName(name: string): boolean {
  const s = (name || '').trim().toLowerCase().replace(/^https?:\/\//i, '').replace(/\/.*$/, '');
  if (!s || s === 'wordpress app' || s === 'my mobile app') return true;
  if (/^(localhost|127\.\d+\.\d+\.\d+|\d{1,3}(?:\.\d{1,3}){3})(:\d+)?(\s+\d+)?$/.test(s)) {
    return true;
  }
  if (/^[a-z0-9-]+\.test(:\d+)?(\s+\d+)?$/.test(s)) {
    return true;
  }
  return false;
}

export function applyAppRename(project: AppProject, rawNextName: string): AppProject {
  const nextName = rawNextName.slice(0, 80);
  const oldName = (project.name || '').trim();
  const trimmedNext = nextName.trim();
  const oldMono = computeMonogram(oldName);
  const curInitials = (project.publish.icon_initials || '').trim().toUpperCase();
  const shouldUpdateInitials =
    !curInitials || curInitials === oldMono || /^\d+$/.test(curInitials);
  const nextInitials =
    shouldUpdateInitials && trimmedNext ? computeMonogram(trimmedNext) : project.publish.icon_initials;

  const updatedScreens = trimmedNext
    ? project.screens.map((scr) => ({
        ...scr,
        blocks: scr.blocks.map((blk) => {
          if (blk.type !== 'header') return blk;
          const curTitle = (blk.title || '').trim();
          if (!curTitle || curTitle === oldName || isRawHostAppName(curTitle)) {
            return { ...blk, title: trimmedNext };
          }
          return blk;
        })
      }))
    : project.screens;

  return {
    ...project,
    name: nextName,
    publish: {
      ...project.publish,
      icon_initials: nextInitials
    },
    screens: updatedScreens
  };
}
