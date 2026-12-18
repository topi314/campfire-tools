<template>
  <div class="min-h-dvh flex flex-col bg-default">
    <main class="flex-1 flex items-center justify-center p-4">
      <slot />
    </main>
    <footer class="py-4 text-center text-xs text-dimmed">
      Campfire Tools ·
      <a href="https://github.com/topi314/campfire-tools" class="hover:text-default underline-offset-2 hover:underline">GitHub</a>
    </footer>
  </div>
</template>
