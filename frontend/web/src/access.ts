import type { CurrentUser } from './services/session';

export default function access(state?: { currentUser?: CurrentUser }) {
  const permissions = new Set(state?.currentUser?.permissions);
  const canReadEvents = permissions.has('crm.events#read');
  const canReadTasks = permissions.has('crm.tasks#read');
  return {
    signedIn: !!state?.currentUser,
    canReadOps: canReadEvents || canReadTasks,
    canReadEvents,
    canReadTasks,
    canWriteTasks: canReadTasks && permissions.has('crm.tasks#manage'),
    canReadCatalog: true,
  };
}
