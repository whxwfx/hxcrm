export default [
  {
    path: '/welcome',
    name: 'welcome',
    icon: 'smile',
    component: './Welcome',
  },
  {
    path: '/catalog',
    name: 'catalog',
    icon: 'book',
    component: './catalog',
  },
  {
    path: '/ops',
    name: 'ops',
    access: 'canReadOps',
    icon: 'dashboard',
    routes: [
      { path: '/ops', redirect: '/ops/events' },
      {
        path: '/ops/events',
        name: 'events',
        access: 'canReadEvents',
        component: './ops/events',
      },
      {
        path: '/ops/tasks',
        name: 'tasks',
        access: 'canReadTasks',
        component: './ops/tasks',
      },
    ],
  },
  {
    path: '/',
    redirect: '/welcome',
  },
  {
    component: './exception/404',
    path: '/*',
  },
];
