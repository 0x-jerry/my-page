<script setup lang="ts">
import AdminPage from './views/AdminPage.vue'
import HomePage from './views/HomePage.vue'

const path = window.location.pathname.replace(/\/+$/, '') || '/'
const isAdmin = path === '/admin'
</script>

<template>
  <AdminPage v-if="isAdmin" />
  <HomePage v-else />
</template>
