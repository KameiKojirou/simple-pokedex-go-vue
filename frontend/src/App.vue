<script setup lang="ts">
  import './app.css'
</script>

<template>
  <div class="flex flex-row justify-center w-full">
    <div class="flex flex-col w-full max-w-7xl">
      <nav class="flex flex-row gap-4 p-4">
        <RouterLink class="btn btn-ghost" to="/">Home</RouterLink>
        <RouterLink class="btn btn-ghost" to="/about">About</RouterLink>
      </nav>
      <main class="w-full p-4">
        <RouterView />
      </main>
    </div>
  </div>
</template>

<style scoped></style>
