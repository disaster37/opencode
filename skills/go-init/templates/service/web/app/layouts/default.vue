<template>
  <UContainer>
    <header class="flex items-center justify-between py-4">
      <NuxtLink to="/" class="text-lg font-semibold no-underline text-inherit">
        {{.AppName}}
      </NuxtLink>
      <UColorModeButton />
    </header>
    <UMain>
      <slot />
    </UMain>
  </UContainer>
</template>
