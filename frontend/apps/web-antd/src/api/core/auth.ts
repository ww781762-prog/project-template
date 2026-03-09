export namespace AuthApi {
  export interface LoginParams {
    password?: string;
    username?: string;
  }

  export interface LoginResult {
    accessToken: string;
  }

  export interface RefreshTokenResult {
    data: string;
    status: number;
  }
}

const MOCK_USERS: Record<
  string,
  { password: string; realName: string; roles: string[]; username: string }
> = {
  vben: { password: '123456', realName: 'Vben', roles: ['super'], username: 'vben' },
  admin: { password: '123456', realName: 'Admin', roles: ['admin'], username: 'admin' },
  jack: { password: '123456', realName: 'Jack', roles: ['user'], username: 'jack' },
};

const MOCK_CODES: Record<string, string[]> = {
  vben: ['AC_100100', 'AC_100110', 'AC_100120', 'AC_100010'],
  admin: ['AC_100010', 'AC_100020', 'AC_100030'],
  jack: ['AC_1000001', 'AC_1000002'],
};

let currentUser: string | null = null;

export async function loginApi(
  data: AuthApi.LoginParams,
): Promise<AuthApi.LoginResult> {
  const { username, password } = data;
  const user = username ? MOCK_USERS[username] : undefined;

  if (!user || user.password !== password) {
    throw new Error('用户名或密码错误');
  }

  currentUser = username!;
  return { accessToken: `mock-token-${username}` };
}

export async function refreshTokenApi(): Promise<AuthApi.RefreshTokenResult> {
  return { data: `mock-token-${currentUser ?? 'vben'}`, status: 0 };
}

export async function logoutApi(): Promise<void> {
  currentUser = null;
}

export async function getAccessCodesApi(): Promise<string[]> {
  return MOCK_CODES[currentUser ?? 'vben'] ?? [];
}

export { currentUser, MOCK_USERS };
