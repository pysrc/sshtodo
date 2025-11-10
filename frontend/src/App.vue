<script setup>

import { onMounted, ref } from 'vue';
import {CheckSSH, CheckChrome, OpenFile, OpenSSHProxy, OpenBrowser} from '../wailsjs/go/main/App'

const sshexists = ref(false);
const chromepath = ref('');

const bindresult = ref('');

const ip = ref('');
const port = ref('22');
const username = ref('root');
const localbind = ref('127.0.0.1:50801');
const checkSSH = async () => {
  sshexists.value = await CheckSSH()
}

const checkChrome = async () => {
  chromepath.value = await CheckChrome()
}

const selectChrome = async () => {
  chromepath.value = await OpenFile();
}

onMounted(() => {
  checkSSH();
  checkChrome();
})

async function sshlogin() {
  let res = await OpenSSHProxy(username.value, localbind.value, ip.value, port.value);
  if(!res) {
    bindresult.value = '连接ssh成功✅';
  }
}

async function openChrome() {
  let res = await OpenBrowser(chromepath.value, localbind.value.split(':')[1], ip.value);
  console.log(res);
}

</script>

<template>
  <div class="container">
    <!-- 状态检测区域 -->
    <div class="status-section">
      <h2 class="section-title">环境检测</h2>
      <div class="status-grid">
        <div class="status-card" :class="{ success: sshexists, error: !sshexists }">
          <div class="status-icon">
            <span v-if="sshexists">✅</span>
            <span v-else>❌</span>
          </div>
          <div class="status-content">
            <div class="status-title">SSH 检测</div>
            <div class="status-desc">隧道连接功能{{ sshexists ? '正常' : '未配置' }}</div>
          </div>
        </div>

        <div class="status-card" :class="{ success: chromepath, error: !chromepath }">
          <div class="status-icon">
            <span v-if="chromepath">✅</span>
            <span v-else>❌</span>
          </div>
          <div class="status-content">
            <div class="status-title">Chrome 检测</div>
            <div v-if="chromepath" class="status-desc">路径：{{ chromepath }}</div>
            <div v-else class="status-desc">未找到 Chrome 浏览器</div>
          </div>
          <button class="btn btn-secondary btn-sm" @click="selectChrome">
            {{ chromepath ? '更改路径' : '选择 Chrome' }}
          </button>
        </div>
      </div>
      
      <div v-if="bindresult" class="alert alert-info">
        <span class="alert-icon">ℹ️</span>
        <span class="alert-text">{{ bindresult }}</span>
      </div>
    </div>

    <!-- SSH 配置区域 -->
    <div class="config-section">
      <h2 class="section-title">SSH 隧道配置</h2>
      <div class="form-grid">
        <div class="form-group">
          <label class="form-label">服务器地址</label>
          <input class="form-input" v-model="ip" placeholder="例如：192.168.1.100" />
        </div>
        <div class="form-group">
          <label class="form-label">端口</label>
          <input class="form-input" v-model="port" type="number" placeholder="默认：22" />
        </div>
        <div class="form-group">
          <label class="form-label">用户名</label>
          <input class="form-input" v-model="username" placeholder="例如：root" />
        </div>
        <div class="form-group full-width">
          <label class="form-label">本地 SOCKS5 绑定地址</label>
          <input class="form-input" v-model="localbind" placeholder="例如：127.0.0.1:1080" />
        </div>
      </div>
      <button class="btn btn-primary" @click="sshlogin" :disabled="!ip || !port || !username">
        <span class="btn-icon">🔗</span>
        连接服务器
      </button>
    </div>

    <!-- 操作区域 -->
    <div class="action-section">
      <button class="btn btn-success btn-large" @click="openChrome" :disabled="!chromepath">
        <span class="btn-icon">🌐</span>
        启动 Chrome 浏览器
      </button>
    </div>
  </div>
</template>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen,
    Ubuntu, Cantarell, 'Helvetica Neue', sans-serif;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  min-height: 100vh;
  padding: 20px;
}

.container {
  max-width: 800px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 24px;
}

/* 区块样式 */
.status-section,
.config-section,
.action-section {
  background: white;
  border-radius: 16px;
  padding: 24px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
}

.section-title {
  font-size: 20px;
  font-weight: 600;
  color: #2d3748;
  margin-bottom: 20px;
  padding-bottom: 12px;
  border-bottom: 2px solid #e2e8f0;
}

/* 状态卡片 */
.status-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 16px;
  margin-bottom: 20px;
}

.status-card {
  display: flex;
  align-items: center;
  padding: 16px;
  border-radius: 12px;
  transition: all 0.3s ease;
  position: relative;
  border: 1px solid #e2e8f0;
}

.status-card.success {
  background: linear-gradient(135deg, #d4edda 0%, #c5e1a5 100%);
  border-color: #81c784;
}

.status-card.error {
  background: linear-gradient(135deg, #ffeaea 0%, #ffcdd2 100%);
  border-color: #e57373;
}

.status-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.status-icon {
  font-size: 32px;
  margin-right: 12px;
}

.status-content {
  flex: 1;
}

.status-title {
  font-weight: 600;
  font-size: 16px;
  color: #2d3748;
  margin-bottom: 4px;
}

.status-desc {
  font-size: 14px;
  color: #4a5568;
  word-break: break-all;
}

/* 表单样式 */
.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  margin-bottom: 20px;
}

.form-group.full-width {
  grid-column: 1 / -1;
}

.form-label {
  display: block;
  font-weight: 500;
  color: #2d3748;
  margin-bottom: 6px;
  font-size: 14px;
}

.form-input {
  width: 100%;
  padding: 12px 16px;
  border: 2px solid #e2e8f0;
  border-radius: 8px;
  font-size: 14px;
  transition: all 0.3s ease;
  background: #f8fafc;
}

.form-input:focus {
  outline: none;
  border-color: #667eea;
  background: white;
  box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
}

.form-input::placeholder {
  color: #a0aec0;
}

/* 按钮样式 */
.btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 12px 24px;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.3s ease;
  position: relative;
  overflow: hidden;
}

.btn-primary {
  background: #667eea;
  color: white;
}

.btn-primary:hover {
  background: #5a67d8;
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.4);
}

.btn-secondary {
  background: #edf2f7;
  color: #4a5568;
}

.btn-secondary:hover {
  background: #e2e8f0;
}

.btn-success {
  background: #48bb78;
  color: white;
}

.btn-success:hover {
  background: #38a169;
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(72, 187, 120, 0.4);
}

.btn-success:disabled {
  background: #cbd5e0;
  cursor: not-allowed;
  transform: none;
  box-shadow: none;
}

.btn-large {
  font-size: 16px;
  padding: 14px 32px;
  width: 100%;
  justify-content: center;
}

.btn-sm {
  position: absolute;
  right: 16px;
  top: 50%;
  transform: translateY(-50%);
  padding: 8px 16px;
  font-size: 12px;
}

/* 提示信息 */
.alert {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border-radius: 8px;
  background: #e3f2fd;
  border: 1px solid #90caf9;
}

.alert-icon {
  font-size: 20px;
}

.alert-text {
  color: #1976d2;
  font-size: 14px;
}

/* 动画效果 */
@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.status-section,
.config-section,
.action-section {
  animation: fadeIn 0.5s ease-out;
}

/* 响应式设计 */
@media (max-width: 640px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
  
  .status-grid {
    grid-template-columns: 1fr;
  }
  
  .btn-sm {
    position: static;
    transform: none;
    margin-top: 12px;
    width: 100%;
  }
}
</style>