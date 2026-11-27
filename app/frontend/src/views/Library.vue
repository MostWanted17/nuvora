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
        <strong>{{ t("nuvora.count.items", { n: count }, count) }}</strong>
        <button
          v-if="mode === 'trash' && count > 0 && canDelete"
          class="nv-btn nv-btn--outline nv-btn--danger"
          @click="emptyAll"
        >
          <Trash2 :size="16" aria-hidden="true" />
          <span>{{ t("nuvora.library.emptyTrash") }}</span>
        </button>
      </div>
    </section>

    <div v-if="loading" class="nv-lib-state">
      {{ t("nuvora.library.loading") }}
    </div>

    <div v-else-if="count === 0" class="nv-lib-state">
      <component :is="meta.emptyIcon" :size="36" aria-hidden="true" />
      <strong>{{ meta.emptyTitle }}</strong>
      <span>{{ meta.emptyText }}</span>
    </div>

    <div v-else class="nv-lib-table" role="table" :aria-label="meta.title">
      <div class="nv-lib-row nv-lib-row--head" role="row">
        <span role="columnheader">{{ t("nuvora.library.name") }}</span>
        <span role="columnheader">{{ t("nuvora.library.location") }}</span>
        <span role="columnheader">
          {{
            mode === "trash"
              ? t("nuvora.library.deleted")
              : t("nuvora.library.modified")
          }}
        </span>
        <span role="columnheader">{{ t("nuvora.library.size") }}</span>
        <span role="columnheader" class="nv-lib-actions">{{
          t("nuvora.library.actions")
        }}</span>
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
              :title="t('nuvora.library.restore')"
              :aria-label="t('nuvora.library.restore')"
              @click="restoreItem(item)"
            >
              <RotateCcw :size="17" />
            </button>
            <button
              v-if="canDelete"
              class="nv-icon-btn nv-icon-btn--danger"
              :title="t('nuvora.library.purge')"
              :aria-label="t('nuvora.library.purge')"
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
                item.starred ? t('nuvora.star.remove') : t('nuvora.star.add')
              "
              :aria-label="
                item.starred ? t('nuvora.star.remove') : t('nuvora.star.add')
              "
              @click="toggleStar(item)"
            >
              <Star :size="17" />
            </button>
            <button
              class="nv-icon-btn"
              :title="t('nuvora.library.openFolder')"
              :aria-label="t('nuvora.library.openFolder')"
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
import { useI18n } from "vue-i18n";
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
const { t } = useI18n();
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
  recent: { title: "nuvora.sidebar.recent", emptyIcon: Clock },
  starred: { title: "nuvora.sidebar.starred", emptyIcon: Star },
  trash: { title: "nuvora.sidebar.trash", emptyIcon: Trash2 },
} as const;

const meta = computed(() => {
  const base = `nuvora.library.${props.mode}`;
  return {
    eyebrow: t(`${base}.eyebrow`),
    title: t(META[props.mode].title),
    hint: t(`${base}.hint`),
    emptyIcon: META[props.mode].emptyIcon,
    emptyTitle: t(`${base}.emptyTitle`),
    emptyText: t(`${base}.emptyText`),
  };
});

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
    $showSuccess(t("nuvora.library.restored", { path: res.path }));
  } catch (e: any) {
    $showError(e);
  }
}

async function purgeItem(item: TrashItem) {
  if (!window.confirm(t("nuvora.library.confirmPurge", { name: item.name }))) {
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
      t("nuvora.library.confirmEmpty", { n: count.value }, count.value)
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
