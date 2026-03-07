const API_KEY = 'change-me-api-key';
const API_SECRET = 'change-me-api-secret';

function buildSignString(params: Record<string, string>): string {
  const keys = Object.keys(params).sort();
  const parts = keys.map((key) => `${key}=${params[key]}`);
  return parts.join('&') + '&secret=' + API_SECRET;
}

async function calculateSignature(data: string): Promise<string> {
  const encoder = new TextEncoder();
  const keyData = encoder.encode(API_SECRET);
  const messageData = encoder.encode(data);

  const key = await crypto.subtle.importKey(
    'raw',
    keyData,
    { name: 'HMAC', hash: 'SHA-256' },
    false,
    ['sign'],
  );

  const signature = await crypto.subtle.sign('HMAC', key, messageData);
  const hashArray = Array.from(new Uint8Array(signature));
  return hashArray.map((b) => b.toString(16).padStart(2, '0')).join('');
}

export async function generateAuthHeaders(
  queryParams?: Record<string, any>,
): Promise<Record<string, string>> {
  const timestamp = Math.floor(Date.now() / 1000).toString();

  const params: Record<string, string> = { timestamp };

  if (queryParams) {
    Object.keys(queryParams).forEach((key) => {
      const value = queryParams[key];
      if (value !== undefined && value !== null) {
        params[key] = String(value);
      }
    });
  }

  const signStr = buildSignString(params);
  const signature = await calculateSignature(signStr);

  return {
    'X-API-Key': API_KEY,
    'X-Timestamp': timestamp,
    'X-Signature': signature,
  };
}
