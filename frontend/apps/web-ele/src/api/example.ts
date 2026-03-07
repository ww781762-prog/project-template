import { requestClient } from '#/api/request';

export interface ExampleRecord {
  id: number;
  name: string;
  description: string;
  status: string;
  createdAt: string;
  updatedAt: string;
}

export interface ExampleQueryParams {
  page?: number;
  limit?: number;
  keyword?: string;
  status?: string;
}

export interface CreateExampleParams {
  name: string;
  description?: string;
  status?: string;
}

export interface UpdateExampleParams {
  name: string;
  description?: string;
  status?: string;
}

interface ListResult {
  items: ExampleRecord[];
  total: number;
}

async function list(params?: ExampleQueryParams) {
  return requestClient.get<ListResult>('/v1/examples', { params });
}

async function getById(id: number) {
  return requestClient.get<ExampleRecord>(`/v1/examples/${id}`);
}

async function create(data: CreateExampleParams) {
  return requestClient.post<ExampleRecord>('/v1/examples', data);
}

async function update(id: number, data: UpdateExampleParams) {
  return requestClient.put<ExampleRecord>(`/v1/examples/${id}`, data);
}

async function remove(id: number) {
  return requestClient.delete(`/v1/examples/${id}`);
}

export const ExampleApi = {
  list,
  getById,
  create,
  update,
  remove,
};
