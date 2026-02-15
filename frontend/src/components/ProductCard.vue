<script setup>
defineProps({
  product: { type: Object, required: true },
})
</script>

<template>
  <div class="card card-sm bg-base-100 shadow-sm border border-base-content/5 w-56 shrink-0 snap-start">
    <figure class="h-36 bg-base-200">
      <img
        v-if="product.image_url"
        :src="product.image_url"
        :alt="product.name"
        class="h-full w-full object-contain p-2"
        loading="lazy"
      />
      <div v-else class="flex items-center justify-center h-full w-full text-base-content/20">
        <svg xmlns="http://www.w3.org/2000/svg" class="w-10 h-10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
          <path d="M10.5 1.5H8.25A2.25 2.25 0 0 0 6 3.75v16.5a2.25 2.25 0 0 0 2.25 2.25h7.5A2.25 2.25 0 0 0 18 20.25V3.75a2.25 2.25 0 0 0-2.25-2.25H13.5m-3 0V3h3V1.5m-3 0h3m-3 18.75h3" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </div>
    </figure>
    <div class="card-body gap-1 p-3">
      <h3 class="card-title text-sm leading-tight line-clamp-2">{{ product.name }}</h3>
      <div class="text-xs text-base-content/60 font-medium">{{ product.brand }}</div>

      <!-- Specs grid -->
      <div class="grid grid-cols-2 gap-x-2 gap-y-0.5 text-[11px] text-base-content/50 mt-1">
        <span v-if="product.ram_gb" class="flex items-center gap-1">
          <svg xmlns="http://www.w3.org/2000/svg" class="w-3 h-3" viewBox="0 0 20 20" fill="currentColor"><path d="M13 7H7v6h6V7Z" /><path fill-rule="evenodd" d="M7 2a1 1 0 0 1 2 0v1h2V2a1 1 0 1 1 2 0v1h2a2 2 0 0 1 2 2v2h1a1 1 0 1 1 0 2h-1v2h1a1 1 0 1 1 0 2h-1v2a2 2 0 0 1-2 2h-2v1a1 1 0 1 1-2 0v-1H9v1a1 1 0 1 1-2 0v-1H5a2 2 0 0 1-2-2v-2H2a1 1 0 1 1 0-2h1V9H2a1 1 0 0 1 0-2h1V5a2 2 0 0 1 2-2h2V2Z" clip-rule="evenodd" /></svg>
          {{ product.ram_gb }} GB
        </span>
        <span v-if="product.storage_gb" class="flex items-center gap-1">
          <svg xmlns="http://www.w3.org/2000/svg" class="w-3 h-3" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M2 4.75C2 3.784 2.784 3 3.75 3h12.5c.966 0 1.75.784 1.75 1.75v10.5A1.75 1.75 0 0 1 16.25 17H3.75A1.75 1.75 0 0 1 2 15.25V4.75Zm6.5 3a.75.75 0 0 0-1.5 0v4.5a.75.75 0 0 0 1.5 0v-4.5Zm3 0a.75.75 0 0 0-1.5 0v4.5a.75.75 0 0 0 1.5 0v-4.5Zm2.25-.75a.75.75 0 0 1 .75.75v4.5a.75.75 0 0 1-1.5 0v-4.5a.75.75 0 0 1 .75-.75Z" clip-rule="evenodd" /></svg>
          {{ product.storage_gb }} GB
        </span>
        <span v-if="product.battery_mah" class="flex items-center gap-1">
          <svg xmlns="http://www.w3.org/2000/svg" class="w-3 h-3" viewBox="0 0 20 20" fill="currentColor"><path d="M11.983 1.907a.75.75 0 0 0-1.292-.657l-8.5 9.5A.75.75 0 0 0 2.75 12h6.572l-1.305 6.093a.75.75 0 0 0 1.292.657l8.5-9.5A.75.75 0 0 0 17.25 8h-6.572l1.305-6.093Z" /></svg>
          {{ product.battery_mah }} mAh
        </span>
        <span v-if="product.display_size" class="flex items-center gap-1">
          <svg xmlns="http://www.w3.org/2000/svg" class="w-3 h-3" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M2 4.25A2.25 2.25 0 0 1 4.25 2h11.5A2.25 2.25 0 0 1 18 4.25v8.5A2.25 2.25 0 0 1 15.75 15h-3.105a3.501 3.501 0 0 0 1.1 1.677A.75.75 0 0 1 13.26 18H6.74a.75.75 0 0 1-.484-1.323A3.501 3.501 0 0 0 7.355 15H4.25A2.25 2.25 0 0 1 2 12.75v-8.5Z" clip-rule="evenodd" /></svg>
          {{ product.display_size }}"
        </span>
      </div>

      <!-- OS / Chipset -->
      <div v-if="product.os || product.chipset" class="text-[10px] text-base-content/40 mt-0.5 line-clamp-1">
        <span v-if="product.chipset">{{ product.chipset }}</span>
        <span v-if="product.chipset && product.os"> · </span>
        <span v-if="product.os">{{ product.os }}</span>
      </div>

      <div class="mt-auto pt-1.5">
        <span class="text-sm font-bold text-primary">${{ product.price.toFixed(2) }}</span>
      </div>
    </div>
  </div>
</template>
