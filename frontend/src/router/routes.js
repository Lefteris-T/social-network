const routes = [
  // Each later issue adds routes under its own marked line only.
  // #7 auth
  { path: '/login', component: () => import('@/pages/AuthPage.vue') },
  { path: '/register', component: () => import('@/pages/AuthPage.vue') },

  {
    path: '/',
    component: () => import('@/layouts/MainLayout.vue'),
    children: [
      { path: '', component: () => import('@/pages/IndexPage.vue') },
      { path: 'second', component: () => import('@/pages/SecondPage.vue') },

      // Each later issue adds routes under its own marked line only.
      // #8 profile-followers
      { path: 'profile/:id', component: () => import('@/pages/ProfilePage.vue') },
      // #9 posts
      // #10 groups
      // #11 chat
    ],
  },

  // Always leave this as last one,
  // but you can also remove it
  {
    path: '/:catchAll(.*)*',
    component: () => import('@/pages/ErrorNotFound.vue'),
  }
]

export default routes
