<template>
  <div>
    <header-bar showMenu showLogo>
      <title />
    </header-bar>

    <section class="nv-page-head">
      <div>
        <p class="nv-page-head__eyebrow">{{ meta.eyebrow }}</p>
        <h1 class="nv-page-head__title">{{ meta.title }}</h1>
        <p class="nv-page-head__path">{{ meta.hint }}</p>
      </div>
      <div class="nv-page-head__stats">
        <strong>{{ count }} {{ count === 1 ? "item" : "itens" }}</strong>
        <button
          v-if="mode === 'trash' && count > 0 && canDelete"
          class="nv-btn nv-btn--outline nv-btn--danger"
          @click="emptyAll"
        >
          <Trash2 :size="16" aria-hidden="true" />
          <span>Esvaziar o Lixo</span>
        </button>
      </div>
    </section>

    <div v-if="loading" class="nv-lib-state">A carregar…</div>

    <div v-else-if="count === 0" class="nv-lib-state">
      <component :is="meta.emptyIcon" :size="36" aria-hidden="true" />
      <strong>{{ meta.emptyTitle }}</strong>
      <span>{{ meta.emptyText }}</span>
    </div>

    <div v-else class="nv-lib-table" role="table" :aria-label="meta.title">
      <div class="nv-lib-row nv-lib-row--head" role="row">
        <span role="columnheader">Nome</span>
        <span role="columnheader">Localização</span>
        <span role="columnheader">
          {{ mode === "trash" ? "Eliminado" : "Modificado" }}
        </span>
        <span role="columnheader">Tamanho</span>
        <span role="columnheader" class="nv-lib-actions">Ações</span>
      </div>

      <template v-if="mode === 'trash'">
        <div
          v-for="item in trashItems"
          :key="item.id"
          class="nv-lib-row"
          role="row"
        >
          <span class="nv-lib-name" role="cell">
            <span
              class="nv-file-icon"
              :data-tone="fileKind(item.name, item.isDir).tone"
            >
              <component :is="iconFor(item.name, item.isDir)" :size="18" />
            </span>
            <span class="nv-lib-name__text">{{ item.name }}</span>
          </span>
          <span class="nv-lib-meta" role="cell">{{
            parentOf(item.originalPath)
          }}</span>
          <span class="nv-lib-meta" role="cell">{{
            formatDate(new Date(item.deletedAt * 1000))
          }}</span>
          <span class="nv-lib-meta" role="cell">{{
            item.isDir && !item.size ? "—" : formatSize(item.size)
          }}</span>
          <span class="nv-lib-actions" role="cell">
            <button
              v-if="canCreate"
              class="nv-icon-btn"
              title="Restaurar"
              aria-label="Restaurar"
              @click="restoreItem(item)"
            >
              <RotateCcw :size="17" />
            </button>
            <button
              v-if="canDelete"
              class="nv-icon-btn nv-icon-btn--danger"
              title="Eliminar definitivamente"
              aria-label="Eliminar definitivamente"
              @click="purgeItem(item)"
            >
              <Trash2 :size="17" />
            </button>
          </span>
        </div>
      </template>

      <template v-else>
        <div
          v-for="item in fileItems"
          :key="item.path"
          class="nv-lib-row nv-lib-row--link"
          role="row"
          tabindex="0"
          @click="open(item.path)"
          @keydown.enter="open(item.path)"
        >
          <span class="nv-lib-name" role="cell">
            <span
              class="nv-file-icon"
              :data-tone="fileKind(item.name, item.isDir).tone"
            >
              <component :is="iconFor(item.name, item.isDir)" :size="18" />
            </span>
            <span class="nv-lib-name__text">{{ item.name }}</span>
          </span>
          <span class="nv-lib-meta" role="cell">{{ parentOf(item.path) }}</span>
          <span class="nv-lib-meta" role="cell">{{
            formatDate(item.modified)
          }}</span>
          <span class="nv-lib-meta" role="cell">{{
            item.isDir ? "—" : formatSize(item.size)
          }}</span>
          <span class="nv-lib-actions" role="cell" @click.stop>
            <button
              class="nv-icon-btn"
              :class="{ 'is-on': item.starred }"
              :title="
                item.starred
                  ? 'Remover de Com estrela'
                  : 'Adicionar a Com estrela'
              "
              :aria-label="
                item.starred
                  ? 'Remover de Com estrela'
                  : 'Adicionar a Com estrela'
              "
              @click="toggleStar(item)"
            >
              <Star :size="17" />
            </button>
            <button
              class="nv-icon-btn"
              title="Abrir a pasta"
              aria-label="Abrir a pasta"
              @click="open(parentOf(item.path))"
            >
              <FolderOpen :size="17" />
            </button>
          </span>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, inject, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  Archive,
  Clock,
  Code,
  File,
  FileSpreadsheet,
  FileText,
  Film,
  Folder,
  FolderOpen,
  Image as ImageIcon,
  Presentation,
  RotateCcw,
  Star,
  Trash2,
} from "lucide-vue-next";
import HeaderBar from "@/components/header/HeaderBar.vue";
import { library } from "@/api";
import type { LibraryFile, TrashItem } from "@/api/library";
import { useAuthStore } from "@/stores/auth";
import { fileKind, formatDate, formatSize } from "@/utils/format";
import { encodePath } from "@/utils/url";

type Mode = "recent" | "starred" | "trash";

const props = defineProps<{ mode: Mode }>();

const $showError = inject<IToastError>("$showError")!;
const $showSuccess = inject<IToastSuccess>("$showSuccess")!;
const router = useRouter();
const route = useRoute();
const authStore = useAuthStore();

const loading = ref(true);
const fileItems = ref<LibraryFile[]>([]);
const trashItems = ref<TrashItem[]>([]);

const canCreate = computed(() => !!authStore.user?.perm.create);
const canDelete = computed(() => !!authStore.user?.perm.delete);

const count = computed(() =>
  props.mode === "trash" ? trashItems.value.length : fileItems.value.length
);

const META = {
  recent: {
    eyebrow: "Atividade",
    title: "Recentes",
    hint: "Ficheiros modificados mais recentemente",
    emptyIcon: Clock,
    emptyTitle: "Ainda não há ficheiros recentes",
    emptyText: "Os ficheiros que criar ou alterar aparecem aqui.",
  },
  starred: {
    eyebrow: "Favoritos",
    title: "Com estrela",
    hint: "Atalhos para os ficheiros e pastas que marcou",
    emptyIcon: Star,
    emptyTitle: "Nenhum item com estrela",
    emptyText:
      "Seleccione um ficheiro ou pasta e use “Adicionar a Com estrela”.",
  },
  trash: {
    eyebrow: "Recuperação",
    title: "Lixo",
    hint: "Os itens são eliminados definitivamente após 30 dias",
    emptyIcon: Trash2,
    emptyTitle: "O Lixo está vazio",
    emptyText: "Os itens que eliminar ficam aqui durante 30 dias.",
  },
} as const;

const meta = computed(() => META[props.mode]);

const ICONS = {
  folder: Folder,
  pdf: FileText,
  doc: FileText,
  sheet: FileSpreadsheet,
  slide: Presentation,
  image: ImageIcon,
  media: Film,
  archive: Archive,
  code: Code,
  text: FileText,
  other: File,
} as const;

const iconFor = (name: string, isDir: boolean) =>
  ICONS[fileKind(name, isDir).tone];

const parentOf = (p: string) => {
  const i = p.replace(/\/+$/, "").lastIndexOf("/");
  return i <= 0 ? "/" : p.slice(0, i);
};

async function load() {
  loading.value = true;
  try {
    if (props.mode === "trash") {
      trashItems.value = await library.trash();
    } else if (props.mode === "starred") {
      fileItems.value = await library.starred();
    } else {
      fileItems.value = await library.recent();
    }
  } catch (e: any) {
    $showError(e);
  } finally {
    loading.value = false;
  }
}

function open(path: string) {
  router.push({ path: `/files${encodePath(path)}` });
}

async function toggleStar(item: LibraryFile) {
  try {
    if (item.starred) {
      await library.unstar(item.path);
      item.starred = false;
      if (props.mode === "starred") {
        fileItems.value = fileItems.value.filter((f) => f.path !== item.path);
      }
    } else {
      await library.star(item.path);
      item.starred = true;
    }
  } catch (e: any) {
    $showError(e);
  }
}

async function restoreItem(item: TrashItem) {
  try {
    const res = await library.restore(item.id);
    trashItems.value = trashItems.value.filter((t) => t.id !== item.id);
    $showSuccess(`Restaurado em ${res.path}`);
  } catch (e: any) {
    $showError(e);
  }
}

async function purgeItem(item: TrashItem) {
  if (
    !window.confirm(
      `Eliminar “${item.name}” definitivamente? Não é possível anular.`
    )
  ) {
    return;
  }
  try {
    await library.purge(item.id);
    trashItems.value = trashItems.value.filter((t) => t.id !== item.id);
  } catch (e: any) {
    $showError(e);
  }
}

async function emptyAll() {
  if (
    !window.confirm(
      `Eliminar definitivamente ${count.value} item(ns) do Lixo? Não é possível anular.`
    )
  ) {
    return;
  }
  try {
    await library.emptyTrash();
    trashItems.value = [];
  } catch (e: any) {
    $showError(e);
  }
}

onMounted(load);
watch(() => route.fullPath, load);
</script>
