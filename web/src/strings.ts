export const t = {
  tabs: { learn: 'Learn', vocabulary: 'Vocabulary', menu: 'Menu' },
  loading: 'Loading your words…',
  loadFailed: 'Could not load your words. Check the connection and try again.',
  retry: 'Try again',
  undo: 'Undo',
  back: 'Back',
  needsConnection: 'Needs connection',
  menu: {
    title: 'Menu',
    settings: 'Settings',
    resetAll: 'Reset all progress',
    about: 'About',
    signOut: 'Sign out',
    signedInAs: (user: string) => `Signed in as ${user}`,
  },
  screens: {
    vocabulary: 'Vocabulary',
    settings: 'Settings',
  },
} as const;
