<script setup>
import { ref, onMounted, nextTick } from 'vue'
import axios from 'axios'
import { marked } from 'marked'

// 响应式数据
const articleTitle = ref('')
const articles = ref([])
const selectedArticle = ref(null)
const generateLoading = ref(false) // 按钮请求接口的loading状态
const listLoading = ref(false) // 文章列表的loading状态
const error = ref('')
const showDetail = ref(false)

// 配置axios基础URL
axios.defaults.baseURL = 'http://localhost:9001/api/v1' // 根据实际后端服务地址调整

// 生成文章
const generateArticle = async () => {
  // 设置按钮请求接口的loading状态
  generateLoading.value = true
  error.value = ''
  
  try {
    // 无输入时传递空字符串
    const response = await axios.post('/article/generate', {
      title: articleTitle.value
    })
    
    // 状态码是200时，特殊处理msg
    if (response.data.msg && response.data.msg.trim()) {
      // 如果msg是"请求成功"，不显示错误，继续刷新列表
      if (response.data.msg.trim() !== '请求成功') {
        error.value = response.data.msg
        return
      }
    }
    
    // 生成成功或msg为"请求成功"时，刷新文章列表
    if (!error.value) {
      // 使用listLoading状态获取最新文章列表
      listLoading.value = true
      const listResponse = await axios.get('/article/list')
      articles.value = listResponse.data.data.list
      articleTitle.value = ''
    }
  } catch (err) {
    // 状态码不是200时，展示错误信息
    if (err.response) {
      error.value = err.response.data?.msg || `请求失败: 状态码 ${err.response.status}`
    } else if (err.request) {
      error.value = '网络请求失败，请检查网络连接'
    } else {
      error.value = `生成文章失败: ${err.message || '未知错误'}`
    }
  } finally {
    // 操作完成后设置相应的loading为false
    generateLoading.value = false
    listLoading.value = false
  }
}

// 获取文章列表
const fetchArticles = async () => {
  // 设置文章列表的loading状态
  listLoading.value = true
  
  try {
    const response = await axios.get('/article/list')
    articles.value = response.data.data.list
  } catch (err) {
    // 不清除错误信息，保留上一次的错误（如果有）
    console.error('获取文章列表失败:', err)
  } finally {
    listLoading.value = false
  }
}

// 查看文章详情
const viewArticleDetail = async (articleId) => {
  generateLoading.value = true // 使用按钮请求的loading状态
  error.value = ''
  
  try {
    const response = await axios.get(`/article/detail/${articleId}`)
    // 先获取数据，再切换视图，避免闪烁
    selectedArticle.value = response.data.data
    
    // 使用nextTick确保数据更新后再切换视图
    await nextTick()
    showDetail.value = true
  } catch (err) {
    error.value = `获取文章详情失败: ${err.message}`
  } finally {
    generateLoading.value = false
  }
}

// 返回文章列表
const backToList = () => {
  showDetail.value = false
  selectedArticle.value = null
}

// 解析Markdown内容
const parseMarkdown = (content) => {
  return marked(content)
}

// 组件挂载时获取文章列表
onMounted(() => {
  fetchArticles()
})
</script>

<template>
  <div class="app-container">
    <header class="app-header">
      <h1>文章生成与管理系统</h1>
    </header>
    
    <main class="main-content">
      <section v-if="!showDetail" class="article-generator">
        <h2>生成新文章</h2>
        <div class="input-group">
          <input 
            v-model="articleTitle" 
            type="text" 
            placeholder="请输入文章主题（可选）"
            class="article-input"
            :disabled="generateLoading"
          />
          <button 
            type="button"
            @click="generateArticle" 
            class="generate-btn"
            :disabled="generateLoading"
          >
            {{ generateLoading ? '生成中...' : '生成文章' }}
          </button>
        </div>
        
        <div v-if="error" class="error-message">
          {{ error }}
        </div>
        
        <section class="article-list-section">
          <h2>文章列表</h2>
          <div v-if="listLoading" class="loading-indicator">
            加载中...
          </div>
          
          <div v-else-if="articles.length === 0" class="empty-state">
            暂无文章，请先生成文章
          </div>
          
          <ul v-else class="article-list">
            <li 
              v-for="article in articles" 
              :key="article.id"
              class="article-item"
              @click="viewArticleDetail(article.id)"
            >
              <h3>{{ article.title }}</h3>
              <p class="article-date">{{ new Date(article.create_time).toLocaleString() }}</p>
            </li>
          </ul>
        </section>
      </section>
      
      <section v-else class="article-detail">
        <div class="detail-header">
          <button @click="backToList" class="back-btn">返回列表</button>
          <h2>文章详情</h2>
        </div>
        
        <div v-if="selectedArticle" class="detail-content">
          <h1>{{ selectedArticle.title }}</h1>
          <p class="detail-date">{{ new Date(selectedArticle.create_time).toLocaleString() }}</p>
          <div 
            class="article-body"
            v-html="parseMarkdown(selectedArticle.content)"
          ></div>
        </div>
      </section>
    </main>
  </div>
</template>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
  background-color: #f5f5f5;
  color: #333;
  line-height: 1.6;
}

.app-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.app-header {
  text-align: center;
  margin-bottom: 40px;
  padding: 20px 0;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border-radius: 8px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
}

.app-header h1 {
  font-size: 2.2rem;
  font-weight: 700;
  margin: 0;
}

.main-content {
  background: white;
  border-radius: 8px;
  padding: 30px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.article-generator h2,
.article-list-section h2,
.article-detail h2 {
  color: #2c3e50;
  margin-bottom: 20px;
  font-size: 1.8rem;
  text-align: left;
}

.input-group {
  display: flex;
  gap: 15px;
  margin-bottom: 20px;
}

.article-input {
  flex: 1;
  padding: 12px 16px;
  font-size: 16px;
  border: 2px solid #ddd;
  border-radius: 6px;
  transition: border-color 0.3s ease;
}

.article-input:focus {
  outline: none;
  border-color: #667eea;
}

.generate-btn {
  padding: 12px 30px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
  border-radius: 6px;
  font-size: 16px;
  font-weight: 600;
  cursor: pointer;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.generate-btn:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.4);
}

.generate-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
  transform: none;
  box-shadow: none;
}

.error-message {
  background: #fff5f5;
  color: #e53e3e;
  padding: 12px 16px;
  border-radius: 6px;
  border-left: 4px solid #e53e3e;
  margin-bottom: 20px;
}

.loading-indicator {
  text-align: center;
  padding: 40px;
  color: #666;
  font-size: 16px;
}

.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: #999;
  font-size: 16px;
}

.article-list {
  list-style: none;
  padding-left: 0;
  margin-left: 0;
}

.article-item {
  padding: 20px;
  border: 1px solid #eee;
  border-radius: 8px;
  margin-bottom: 15px;
  cursor: pointer;
  transition: all 0.3s ease;
  text-align: left;
  background: #fafafa;
}

.article-item:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  border-color: #667eea;
}

.article-item h3 {
  color: #2c3e50;
  margin-bottom: 8px;
  font-size: 1.2rem;
}

.article-date {
  color: #7f8c8d;
  font-size: 0.9rem;
}

.article-detail .detail-header {
  display: flex;
  align-items: center;
  gap: 20px;
  margin-bottom: 30px;
}

.back-btn {
  padding: 8px 20px;
  background: #ecf0f1;
  color: #2c3e50;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  transition: background-color 0.3s ease;
}

.back-btn:hover {
  background: #dfe6e9;
}

.detail-content h1 {
  color: #2c3e50;
  margin-bottom: 15px;
  font-size: 2rem;
  line-height: 1.3;
}

.detail-date {
  color: #7f8c8d;
  margin-bottom: 30px;
  padding-bottom: 15px;
  border-bottom: 1px solid #eee;
}

.article-body {
  font-size: 1.1rem;
  line-height: 1.8;
  color: #34495e;
}

/* Markdown样式 */
.article-body h1,
.article-body h2,
.article-body h3,
.article-body h4,
.article-body h5,
.article-body h6 {
  margin-top: 1.5em;
  margin-bottom: 0.8em;
  color: #2c3e50;
}

.article-body p {
  margin-bottom: 1em;
}

.article-body ul,
.article-body ol {
  margin-left: 2em;
  margin-bottom: 1em;
}

.article-body li {
  margin-bottom: 0.5em;
}

.article-body code {
  background: #f8f8f8;
  padding: 0.2em 0.4em;
  border-radius: 3px;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 0.9em;
}

.article-body pre {
  background: #f8f8f8;
  padding: 1em;
  border-radius: 6px;
  overflow-x: auto;
  margin-bottom: 1em;
}

.article-body pre code {
  padding: 0;
  background: none;
}

.article-body blockquote {
  border-left: 4px solid #667eea;
  padding-left: 1em;
  margin-left: 0;
  color: #7f8c8d;
  font-style: italic;
  margin-bottom: 1em;
}

/* 动画和过渡效果 */
  .main-content {
    transition: opacity 0.3s ease, transform 0.1s ease;
  }
  
  /* 防止页面闪烁的优化 */
  body {
    overflow-anchor: none;
  }
  
  /* 优化加载状态切换 */
    .generate-btn {
      transition: all 0.3s ease;
    }
    
    /* 优化列表加载指示器显示 */
    .loading-indicator {
      opacity: 0.8;
      transition: opacity 0.3s ease;
    }
    
    /* 响应式设计 */
@media (max-width: 768px) {
  .app-container {
    padding: 10px;
  }
  
  .app-header h1 {
    font-size: 2rem;
  }
  
  .main-content {
    padding: 20px;
  }
  
  .input-group {
    flex-direction: column;
  }
  
  .generate-btn {
    width: 100%;
  }
}
</style>
