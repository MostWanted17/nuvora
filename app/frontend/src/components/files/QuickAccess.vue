<template>
  <section
    v-if="folders.length"
    class="nv-quick"
    aria-labelledby="nv-quick-heading"
  >
    <div class="nv-quick__head">
      <h2 id="nv-quick-heading">{{ $t("nuvora.quick.title") }}</h2>
      <span>{{ $t("nuvora.quick.subtitle") }}</span>
    </div>
    <div class="nv-quick__grid">
      <router-link
        v-for="f in folders"
        :key="f.path"
        class="nv-quick__card"
        :to="'/files' + encodePath(f.path) + '/'"
        :title="f.path"
      >
        <span class="nv-file-icon" data-tone="folder">
          <Folder :size="20" aria-hidden="true" />
        </span>
        <span class="nv-quick__text">
          <strong>{{ f.name }}</strong>
          <small
            >{{ $t("nuvora.quick.files", { n: f.files }, f.files) }} ·
            {{ formatSize(f.size) }}</small
          >
        </span>
        <ChevronRight :size="18" aria-hidden="true" class="nv-quick__chevron" />
      </router-link>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ChevronRight, Folder } from "lucide-vue-next";
import { library } from "@/api";
import type { QuickFolder } from "@/api/library";
import { formatSize } from "@/utils/format";
import { encodePath } from "@/utils/url";

const folders = ref<QuickFolder[]>([]);

onMounted(async () => {
  try {
    folders.value = await library.quickAccess();
  } catch {
    // O Acesso rápido é opcional: em caso de erro, simplesmente não aparece.
    folders.value = [];
  }
});
</script>
