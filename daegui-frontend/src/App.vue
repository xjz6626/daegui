<template>
  <el-container class="layout-container">
    <el-aside width="200px" class="aside">
      <div class="logo">Dae GUI</div>
      <el-menu
        router
        :default-active="$route.path"
        class="el-menu-vertical"
        background-color="#304156"
        text-color="#bfcbd9"
        active-text-color="#409EFF"
      >
        <el-menu-item index="/">
          <el-icon><Monitor /></el-icon>
          <span>仪表盘 (状态)</span>
        </el-menu-item>
        <el-menu-item index="/global">
          <el-icon><Setting /></el-icon>
          <span>全局设置 (Global)</span>
        </el-menu-item>
        </el-menu>
    </el-aside>

    <el-container>
      <el-header class="header">
        <h2>Dae 透明代理配置中心</h2>
      </el-header>
      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { Monitor, Setting } from '@element-plus/icons-vue'
</script>

<style>
body {
  margin: 0;
  padding: 0;
  font-family: "Helvetica Neue", Helvetica, "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", "微软雅黑", Arial, sans-serif;
  background-color: #f0f2f5;
}
.layout-container {
  height: 100vh;
}
.aside {
  background-color: #304156;
}
.logo {
  height: 60px;
  line-height: 60px;
  text-align: center;
  color: #fff;
  font-size: 20px;
  font-weight: bold;
  border-bottom: 1px solid #1f2d3d;
}
.header {
  background-color: #fff;
  box-shadow: 0 1px 4px rgba(0,21,41,.08);
  line-height: 60px;
}
.header h2 {
  margin: 0;
  font-size: 18px;
  color: #333;
}
.main-content {
  padding: 20px;
}
.el-menu-vertical {
  border-right: none;
}
</style>
