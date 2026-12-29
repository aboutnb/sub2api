export const QQ_COUPONS_PATH = '/admin/qqbot/coupons'

export const qqSections = [
  { key: 'operations', icon: 'activity', pages: [
    { path: '/admin/qqbot/overview', name: 'overview' },
    { path: '/admin/qqbot/records', name: 'records' },
  ] },
  { key: 'people', icon: 'users', pages: [
    { path: '/admin/qqbot/groups', name: 'groups' },
    { path: '/admin/qqbot/bindings', name: 'bindings' },
  ] },
  { key: 'incentives', icon: 'gift', pages: [
    { path: '/admin/qqbot/activities', name: 'activities' },
    { path: QQ_COUPONS_PATH, name: 'coupons' },
  ] },
  { key: 'system', icon: 'cog', pages: [
    { path: '/admin/qqbot/setup', name: 'setup' },
    { path: '/admin/qqbot/config', name: 'config' },
  ] },
] as const

// The task directory and in-page search share the same deep links.
export const qqTasks = [
  { key: 'connection', icon: 'link', links: [
    { to: '/admin/qqbot/setup', label: 'qqbot.simple.setup' },
    { to: '/admin/qqbot/config?tab=connection', label: 'qqbot.connection', keywords: 'credentials' },
    { to: '/admin/qqbot/records?tab=diagnostics', label: 'qqbot.simple.diagnostics' },
    { to: '/admin/qqbot/records?tab=history', label: 'qqbot.workspace.history' },
  ] },
  { key: 'community', icon: 'users', links: [
    { to: '/admin/qqbot/groups', label: 'qqbot.workbench.groups', keywords: 'policies' },
    { to: '/admin/qqbot/groups?tab=group-admins', label: 'qqbot.groupAdmins.title' },
    { to: '/admin/qqbot/groups?tab=moderation', label: 'qqbot.moderation.title' },
    { to: '/admin/qqbot/records?tab=moderation', label: 'qqbot.workbench.moderationLog' },
  ] },
  { key: 'assistant', icon: 'chat', links: [
    { to: '/admin/qqbot/config?tab=chat', label: 'qqbot.ai' },
    { to: '/admin/qqbot/config?tab=images', label: 'qqbot.images' },
    { to: '/admin/qqbot/config?tab=autonomous', label: 'qqbot.workbench.interaction', keywords: 'knowledge' },
    { to: '/admin/qqbot/config?tab=commands', label: 'qqbot.customCommands' },
  ] },
  { key: 'engagement', icon: 'trophy', links: [
    { to: '/admin/qqbot/activities?tab=checkin', label: 'qqbot.checkinTitle' },
    { to: '/admin/qqbot/activities?tab=lottery', label: 'qqbot.lotteryTitle' },
    { to: '/admin/qqbot/activities?tab=growth', label: 'qqbot.growth.tab' },
    { to: '/admin/qqbot/activities?tab=invite', label: 'qqbot.inviteTitle' },
    { to: '/admin/qqbot/activities?tab=rankings', label: 'qqbot.rankings.tab' },
    { to: '/admin/qqbot/activities?tab=templates', label: 'qqbot.simple.templates' },
    { to: '/admin/qqbot/activities?tab=preview', label: 'qqbot.workspace.preview' },
    { to: '/admin/qqbot/records?tab=activities', label: 'qqbot.recordsTitle' },
  ] },
  { key: 'members', icon: 'wallet', links: [
    { to: '/admin/qqbot/bindings', label: 'qqbot.bindingsTitle' },
    { to: '/admin/qqbot/bindings?tab=transfer', label: 'qqbot.transferTitle' },
    { to: '/admin/qqbot/bindings?tab=history', label: 'qqbot.workspace.transferHistory' },
    { to: '/admin/qqbot/activities?tab=rewards', label: 'qqbot.redemption.title' },
    { to: QQ_COUPONS_PATH, label: 'coupon.adminTitle' },
  ] },
  { key: 'delivery', icon: 'messages', links: [
    { to: '/admin/qqbot/config?tab=notifications', label: 'qqbot.workbench.notifications', keywords: 'push' },
    { to: '/admin/qqbot/config?tab=limits', label: 'qqbot.limits', keywords: 'quota' },
    { to: '/admin/qqbot/records?tab=tasks', label: 'qqbot.workspace.tasks' },
    { to: '/admin/qqbot/records?tab=notifications', label: 'qqbot.workbench.deliveryLog' },
  ] },
] as const
