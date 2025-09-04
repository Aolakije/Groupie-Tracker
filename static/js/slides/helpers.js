export const fmtDate = (iso) => {
    if (!iso) return '—';
    try { return new Date(iso).toLocaleDateString(); } catch { return iso; }
};

export function formatMembers(a) {
    const count = Number(a.memberCount ?? (Array.isArray(a.members) ? a.members.length : 0));
    if (count === 1) return 'Solo Band';
    if (!count || Number.isNaN(count)) return '—';
    return `${count} members`;
}