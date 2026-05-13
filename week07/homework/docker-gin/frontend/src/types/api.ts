// frontend/src/types/api.ts

// 1. 登录返回的数据结构
export interface LoginResponse {
  message: string;
  token: string;
}

// 2. 单词本的数据结构 (完美对应 Go 里的 models.Word)
export interface WordData {
  id?: number;          // 加问号表示可选，因为新增时没有 id
  user_id?: number;
  word: string;
  definition: string;
  examples: string[];
  ai_provider: string;
  created_at?: string;
}

// 3. 列表分页的返回结构
export interface WordListResponse {
  total: number;
  page: number;
  page_size: number;
  data: WordData[];
}