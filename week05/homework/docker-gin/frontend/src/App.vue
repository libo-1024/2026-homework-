<template>
  <div class="app-container">
    <!-- ================= 1. 认证模块 (未登录时显示) ================= -->
    <div v-if="!isLoggedIn" class="auth-card">
      <h2 class="title">{{ isLoginMode ? '欢迎回来' : '注册新账号' }}</h2>
      
      <div class="form-group">
        <label>用户名</label>
        <!-- v-model 实现了双向数据绑定：用户输入什么，username 变量就是什么 -->
        <input v-model="username" type="text" placeholder="请输入用户名" />
      </div>
      <div class="form-group">
        <label>密码</label>
        <input v-model="password" type="password" placeholder="请输入密码 (至少6位)" />
      </div>
      
      <button class="primary-btn" @click="handleAuth">
        {{ isLoginMode ? '登 录' : '注 册' }}
      </button>
      
      <p class="toggle-text" @click="isLoginMode = !isLoginMode">
        {{ isLoginMode ? '没有账号？点击注册' : '已有账号？点击登录' }}
      </p>
    </div>

    <!-- ================= 2. 主控制台模块 (登录后显示) ================= -->
    <div v-else class="dashboard">
      <!-- 顶部导航条 -->
      <header class="header">
        <h1>🚀 智能英语学习助手</h1>
        <button class="logout-btn" @click="handleLogout">退出登录</button>
      </header>

      <!-- 主体内容区：左右分栏布局 -->
      <div class="main-content">
        
        <!-- 左侧：搜索与 AI 结果区 -->
        <div class="left-panel">
          <!-- 搜索控制台卡片 -->
          <div class="card search-card">
            <h3>智能查询</h3>
            <div class="search-bar">
              <input 
                v-model="searchWord" 
                type="text" 
                placeholder="输入想要查询的英文单词..." 
                @keyup.enter="handleSearch"
              />
              <select v-model="aiProvider">
                <option value="qwen">通义千问 (Qwen)</option>
                <option value="deepseek">DeepSeek</option>
              </select>
              <button class="primary-btn" :disabled="loading" @click="handleSearch">
                {{ loading ? '思考中...' : '🔍 查询' }}
              </button>
            </div>
          </div>

          <!-- 搜索结果卡片 -->
          <div v-if="searchResult" class="card result-card">
            <div class="result-header">
              <h2 class="word-title">{{ searchResult.word }}</h2>
              <span class="ai-badge">来源: {{ searchResult.ai_provider }}</span>
            </div>
            <p class="definition"><strong>释义：</strong>{{ searchResult.definition }}</p>
            
            <div class="examples">
              <strong>例句：</strong>
              <ul>
                <li v-for="(ex, index) in searchResult.examples" :key="index">{{ ex }}</li>
              </ul>
            </div>
            
            <button class="save-btn" @click="handleSaveWord">
              💾 保存到我的单词本
            </button>
          </div>
        </div>

        <!-- 右侧：个人单词本展示区 -->
        <div class="right-panel">
          <div class="card wordbook-card">
            <h3>📚 我的单词本</h3>
            <div class="word-list">
              <div v-if="wordList.length === 0" class="empty-tip">
                单词本空空如也，快去查个单词保存吧！
              </div>
              <!-- v-for 循环渲染单词列表 -->
              <div v-for="item in wordList" :key="item.id" class="word-item">
                <div class="word-item-header">
                  <strong>{{ item.word }}</strong>
                  <button class="delete-btn" @click="handleDelete(item.id!)">删除</button>
                </div>
                <p class="word-item-def">{{ item.definition }}</p>
              </div>
            </div>
          </div>
        </div>

      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import http from './utils/request';
import type { LoginResponse, WordData, WordListResponse } from './types/api';

// ================= 状态管理 (State) =================
// 认证相关状态
const isLoggedIn = ref<boolean>(!!localStorage.getItem('token'));
const isLoginMode = ref<boolean>(true); // true 为登录模式，false 为注册模式
const username = ref('');
const password = ref('');

// 业务相关状态
const searchWord = ref('');
const aiProvider = ref('qwen'); // 默认下拉框选中 qwen
const searchResult = ref<WordData | null>(null);
const loading = ref(false);

// 单词本状态
const wordList = ref<WordData[]>([]);

// ================= 逻辑处理函数 (Methods) =================

// 初始化：如果已登录，自动拉取单词本
onMounted(() => {
  if (isLoggedIn.value) {
    fetchWordbook();
  }
});

// 1. 处理注册/登录
const handleAuth = async () => {
  if (!username.value || password.value.length < 6) {
    alert('请填写用户名，且密码至少6位');
    return;
  }
  
  try {
    const url = isLoginMode.value ? '/api/login' : '/api/register';
    const data = await http.post<LoginResponse | any>(url, {
      username: username.value,
      password: password.value
    });
    
    if (isLoginMode.value) {
      localStorage.setItem('token', data.token);
      isLoggedIn.value = true;
      alert('登录成功！');
      fetchWordbook(); // 登录成功后立刻拉取单词本
    } else {
      alert('注册成功，请登录！');
      isLoginMode.value = true; // 注册成功后切换回登录面板
    }
  } catch (error: any) {
    alert((isLoginMode.value ? '登录失败: ' : '注册失败: ') + (error.response?.data?.error || error.message));
  }
};

// 2. 退出登录
const handleLogout = () => {
  localStorage.removeItem('token');
  isLoggedIn.value = false;
  searchResult.value = null;
  wordList.value = [];
  username.value = '';
  password.value = '';
};

// 3. 处理查询单词
const handleSearch = async () => {
  if (!searchWord.value.trim()) return;
  
  loading.value = true;
  searchResult.value = null; // 清空旧结果
  
  try {
    const data = await http.get<WordData>('/api/words/query', {
      params: {
        word: searchWord.value,
        ai_provider: aiProvider.value
      }
    });
    searchResult.value = data;
  } catch (error: any) {
    alert('查询失败: ' + (error.response?.data?.error || error.message));
  } finally {
    loading.value = false;
  }
};

// 4. 保存单词到数据库
const handleSaveWord = async () => {
  if (!searchResult.value) return;
  
  try {
    await http.post('/api/words', searchResult.value);
    alert('保存成功！');
    fetchWordbook(); // 保存成功后，刷新右侧单词本列表！
  } catch (error: any) {
    alert('保存失败: ' + (error.response?.data?.error || error.message));
  }
};

// 5. 获取单词本列表
const fetchWordbook = async () => {
  try {
    // 这里简单拉取第一页，每页查50个以便展示
    const res = await http.get<WordListResponse>('/api/words', {
      params: { page: 1, page_size: 50 }
    });
    // 注意：我们之前定义了 WordListResponse 包含 total, data 等字段
    wordList.value = res.data; 
  } catch (error) {
    console.error('获取单词本失败', error);
  }
};

// 6. 删除单词
const handleDelete = async (id: number) => {
  if (!confirm('确定要删除这个单词吗？')) return;
  
  try {
    await http.delete(`/api/words/${id}`);
    fetchWordbook(); // 删除后刷新列表
  } catch (error: any) {
    alert('删除失败: ' + (error.response?.data?.error || error.message));
  }
};
</script>

<style scoped>
/* ================= CSS 样式区域 ================= */
/* 作为一个全栈，写一手干净的 CSS 是基本功。这里使用了现代的 Flexbox 布局 */

.app-container {
  min-height: 100vh;
  background-color: #f1f5f9;
  font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
  display: flex;
  justify-content: center;
  align-items: center;
}

/* --- 卡片通用样式 --- */
.card {
  background: white;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 4px 6px -1px rgb(0 0 0 / 0.1), 0 2px 4px -2px rgb(0 0 0 / 0.1);
}

/* --- 登录注册居中卡片 --- */
.auth-card {
  background: white;
  padding: 40px;
  border-radius: 16px;
  box-shadow: 0 10px 15px -3px rgb(0 0 0 / 0.1);
  width: 100%;
  max-width: 400px;
}
.title { text-align: center; color: #1e293b; margin-bottom: 24px; }
.form-group { margin-bottom: 16px; }
.form-group label { display: block; margin-bottom: 8px; color: #475569; font-weight: 500; }
.form-group input { 
  width: 100%; padding: 10px; border: 1px solid #cbd5e1; 
  border-radius: 6px; box-sizing: border-box; outline: none;
}
.form-group input:focus { border-color: #3b82f6; box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1); }
.toggle-text { text-align: center; margin-top: 16px; color: #3b82f6; cursor: pointer; font-size: 14px;}
.toggle-text:hover { text-decoration: underline; }

/* --- 按钮样式 --- */
button { cursor: pointer; border: none; border-radius: 6px; font-weight: 600; transition: all 0.2s; }
.primary-btn { width: 100%; padding: 12px; background-color: #3b82f6; color: white; }
.primary-btn:hover { background-color: #2563eb; }
.primary-btn:disabled { background-color: #94a3b8; cursor: not-allowed; }
.logout-btn { padding: 8px 16px; background-color: #ef4444; color: white; }
.logout-btn:hover { background-color: #dc2626; }
.save-btn { padding: 10px 20px; background-color: #10b981; color: white; margin-top: 16px;}
.save-btn:hover { background-color: #059669; }
.delete-btn { padding: 4px 8px; background-color: #fee2e2; color: #ef4444; font-size: 12px;}
.delete-btn:hover { background-color: #fecaca; }

/* --- 主工作区布局 (登录后) --- */
.dashboard { width: 100%; max-width: 1200px; height: 100vh; display: flex; flex-direction: column; }
.header { 
  display: flex; justify-content: space-between; align-items: center; 
  padding: 20px; background: white; margin-bottom: 20px; box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}
.header h1 { margin: 0; font-size: 20px; color: #0f172a; }

.main-content { display: flex; gap: 24px; padding: 0 20px; flex: 1; overflow: hidden; }

/* 左侧栏：搜索与结果 */
.left-panel { flex: 2; display: flex; flex-direction: column; gap: 24px; }
.search-bar { display: flex; gap: 12px; margin-top: 16px; }
.search-bar input { flex: 1; padding: 10px; border: 1px solid #cbd5e1; border-radius: 6px; }
.search-bar select { padding: 10px; border: 1px solid #cbd5e1; border-radius: 6px; background: white;}
.search-bar .primary-btn { width: auto; padding: 0 24px; }

.result-card { background: linear-gradient(to right bottom, #ffffff, #f8fafc); border: 1px solid #e2e8f0;}
.result-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px;}
.word-title { margin: 0; font-size: 32px; color: #1e293b; }
.ai-badge { background: #e0f2fe; color: #0369a1; padding: 4px 12px; border-radius: 999px; font-size: 12px; font-weight: bold;}
.definition { font-size: 18px; color: #334155; line-height: 1.6; }
.examples { margin-top: 20px; background: #f1f5f9; padding: 16px; border-radius: 8px;}
.examples ul { margin: 10px 0 0 0; padding-left: 20px; color: #475569; line-height: 1.8;}

/* 右侧栏：单词本 */
.right-panel { flex: 1; display: flex; flex-direction: column; }
.wordbook-card { flex: 1; display: flex; flex-direction: column; overflow: hidden; }
.word-list { overflow-y: auto; margin-top: 16px; padding-right: 8px; }
.empty-tip { text-align: center; color: #94a3b8; padding: 40px 0; }
.word-item { padding: 12px; border: 1px solid #e2e8f0; border-radius: 8px; margin-bottom: 12px; transition: all 0.2s;}
.word-item:hover { border-color: #cbd5e1; box-shadow: 0 2px 4px rgba(0,0,0,0.05); }
.word-item-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;}
.word-item-def { margin: 0; color: #64748b; font-size: 14px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis;}
</style>