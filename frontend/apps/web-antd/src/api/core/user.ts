import type { UserInfo } from '@vben/types';

import { currentUser, MOCK_USERS } from './auth';

export async function getUserInfoApi(): Promise<UserInfo> {
  const username = currentUser ?? 'vben';
  const user = MOCK_USERS[username];

  return {
    avatar: '',
    desc: '',
    homePath: '',
    realName: user?.realName ?? 'Vben',
    roles: user?.roles ?? ['super'],
    token: `mock-token-${username}`,
    userId: username === 'vben' ? '0' : username === 'admin' ? '1' : '2',
    username,
  };
}
