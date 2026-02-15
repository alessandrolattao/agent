<script setup>
import { computed } from 'vue'
import MarkdownIt from 'markdown-it'
import ProductCard from './ProductCard.vue'

const props = defineProps({
  role: { type: String, required: true },
  content: { type: String, required: true },
  loading: { type: Boolean, default: false },
  products: { type: Array, default: null },
})

const md = new MarkdownIt({ breaks: true, linkify: true })

const rendered = computed(() => {
  // Strip markdown images since we render product cards instead
  const cleaned = props.content.replace(/!\[.*?\]\(.*?\)/g, '').trim()
  return md.render(cleaned)
})
const isUser = computed(() => props.role === 'user')
</script>

<template>
  <div class="mb-4">
    <!-- Chat bubble -->
    <div
      class="chat"
      :class="isUser ? 'chat-start' : 'chat-end'"
    >
      <!-- Avatar -->
      <div class="chat-image avatar">
        <div
          class="w-10 rounded-full flex items-center justify-center"
          :class="isUser
            ? 'bg-base-content/10 text-base-content/70'
            : 'bg-gradient-to-br from-primary to-secondary text-white'"
        >
          <svg
            v-if="isUser"
            xmlns="http://www.w3.org/2000/svg"
            class="w-5 h-5"
            viewBox="0 0 20 20"
            fill="currentColor"
          >
            <path d="M10 8a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM3.465 14.493a1.23 1.23 0 0 0 .41 1.412A9.957 9.957 0 0 0 10 18c2.31 0 4.438-.784 6.131-2.1.43-.333.604-.903.408-1.41a7.002 7.002 0 0 0-13.074.003Z" />
          </svg>
          <svg
            v-else
            xmlns="http://www.w3.org/2000/svg"
            class="w-5 h-5"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M9.813 15.904 9 18.75l-.813-2.846a4.5 4.5 0 0 0-3.09-3.09L2.25 12l2.846-.813a4.5 4.5 0 0 0 3.09-3.09L9 5.25l.813 2.846a4.5 4.5 0 0 0 3.09 3.09L15.75 12l-2.846.813a4.5 4.5 0 0 0-3.09 3.09Z" />
          </svg>
        </div>
      </div>

      <!-- Header -->
      <div class="chat-header text-xs opacity-40 mb-0.5 font-medium">
        {{ isUser ? 'Tu' : 'Assistente' }}
      </div>

      <!-- Bubble -->
      <div
        class="chat-bubble max-w-[85%] sm:max-w-[75%]"
        :class="isUser
          ? 'chat-bubble-primary'
          : 'bg-base-300 text-base-content'"
      >
        <!-- Loading dots -->
        <div
          v-if="loading"
          class="flex items-center gap-1 py-1 px-1"
        >
          <span class="loading loading-dots loading-sm text-base-content/50" />
        </div>

        <!-- User message (plain text) -->
        <span v-else-if="isUser" class="whitespace-pre-wrap">{{ content }}</span>

        <!-- AI message (markdown) -->
        <div
          v-else
          class="chat-markdown prose prose-sm max-w-none prose-invert
                 prose-p:my-1.5 prose-p:leading-relaxed
                 prose-ul:my-2 prose-ol:my-2 prose-li:my-0.5
                 prose-headings:my-3 prose-headings:font-semibold
                 prose-pre:bg-base-100 prose-pre:text-base-content prose-pre:rounded-lg prose-pre:text-[13px]
                 prose-code:text-accent prose-code:text-[13px] prose-code:font-medium
                 prose-code:before:content-[''] prose-code:after:content-['']
                 prose-a:text-primary prose-a:no-underline hover:prose-a:underline
                 prose-strong:text-base-content prose-strong:font-semibold
                 prose-blockquote:border-primary/30 prose-blockquote:text-base-content/70
                 prose-hr:border-base-content/10
                 prose-table:text-sm prose-th:text-base-content/70 prose-td:text-base-content/60
                 prose-img:hidden"
          v-html="rendered"
        />
      </div>
    </div>

    <!-- Product cards (separate block, full width) -->
    <div
      v-if="products && products.length"
      class="mt-2 -mx-4 sm:-mx-6 px-4 sm:px-6"
    >
      <div class="flex gap-3 overflow-x-auto pb-3 snap-x snap-mandatory no-scrollbar">
        <ProductCard
          v-for="p in products"
          :key="p.id"
          :product="p"
        />
      </div>
    </div>
  </div>
</template>

<style scoped>
.no-scrollbar::-webkit-scrollbar {
  display: none;
}
.no-scrollbar {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
</style>
