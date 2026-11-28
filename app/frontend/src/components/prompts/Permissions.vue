<template>
  <div class="card floating nv-perms">
    <div class="card-title">
      <h2>{{ t("nuvora.permissions.title") }}</h2>
    </div>

    <div class="card-content">
      <p class="nv-perms__name">
        <code>{{ item?.name }}</code>
      </p>

      <table class="nv-perms__grid">
        <thead>
          <tr>
            <th></th>
            <th v-for="b in bits" :key="b.key" scope="col">
              {{ t(`nuvora.permissions.${b.key}`) }}
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="w in who" :key="w.key">
            <th scope="row">{{ t(`nuvora.permissions.${w.key}`) }}</th>
            <td v-for="b in bits" :key="b.key">
              <input
                type="checkbox"
                :checked="has(w.shift, b.value)"
                :aria-label="`${t(`nuvora.permissions.${w.key}`)}: ${t(`nuvora.permissions.${b.key}`)}`"
                @change="toggle(w.shift, b.value)"
              />
            </td>
          </tr>
        </tbody>
      </table>

      <label class="nv-perms__octal">
        {{ t("nuvora.permissions.octal") }}
        <input
          id="focus-prompt"
          class="input"
          type="text"
          inputmode="numeric"
          maxlength="4"
          v-model="octal"
          @keyup.enter="submit"
        />
        <code>{{ symbolic }}</code>
      </label>

      <label v-if="item?.isDir" class="nv-perms__recursive">
        <input type="checkbox" v-model="recursive" />
        {{ t("nuvora.permissions.recursive") }}
      </label>
    </div>

    <div class="card-action">
      <button
        class="button button--flat button--grey"
        @click="layoutStore.closeHovers"
        :title="t('buttons.cancel')"
      >
        {{ t("buttons.cancel") }}
      </button>
      <button
        class="button button--flat"
        type="submit"
        :disabled="!valid || saving"
        @click="submit"
        :title="t('nuvora.permissions.apply')"
      >
        {{ t("nuvora.permissions.apply") }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, inject, ref } from "vue";
import { useI18n } from "vue-i18n";
import { files as api } from "@/api";
import { useFileStore } from "@/stores/file";
import { useLayoutStore } from "@/stores/layout";

const { t } = useI18n();
const fileStore = useFileStore();
const layoutStore = useLayoutStore();
const $showError = inject<(e: unknown) => void>("$showError")!;

// Go's os.FileMode keeps setuid/setgid/sticky outside the permission bits.
const GO_SETUID = 1 << 23;
const GO_SETGID = 1 << 22;
const GO_STICKY = 1 << 20;

const who = [
  { key: "owner", shift: 6 },
  { key: "group", shift: 3 },
  { key: "others", shift: 0 },
];
const bits = [
  { key: "read", value: 4, letter: "r" },
  { key: "write", value: 2, letter: "w" },
  { key: "execute", value: 1, letter: "x" },
];

const item = computed(() => {
  const req = fileStore.req;
  if (!req) return null;
  if (!fileStore.isListing) return req;
  return fileStore.selectedCount === 1
    ? req.items[fileStore.selected[0]]
    : null;
});

function toUnix(goMode: number): number {
  const m = goMode >>> 0;
  let unix = m & 0o777;
  if (m & GO_SETUID) unix |= 0o4000;
  if (m & GO_SETGID) unix |= 0o2000;
  if (m & GO_STICKY) unix |= 0o1000;
  return unix;
}

const mode = ref(toUnix(item.value?.mode ?? 0o644));
const recursive = ref(false);
const saving = ref(false);

const octal = computed({
  get: () => mode.value.toString(8).padStart(3, "0"),
  set: (v: string) => {
    if (/^[0-7]{3,4}$/.test(v)) mode.value = parseInt(v, 8);
    else mode.value = NaN;
  },
});
const valid = computed(() => Number.isInteger(mode.value) && !!item.value);

const has = (shift: number, value: number) =>
  valid.value && ((mode.value >> shift) & value) !== 0;

function toggle(shift: number, value: number) {
  const base = Number.isInteger(mode.value) ? mode.value : 0;
  mode.value = base ^ (value << shift);
}

const symbolic = computed(() => {
  if (!valid.value) return "";
  return who
    .map((w) =>
      bits
        .map((b) =>
          ((mode.value >> w.shift) & b.value) !== 0 ? b.letter : "-"
        )
        .join("")
    )
    .join("");
});

async function submit() {
  if (!valid.value || !item.value) return;
  saving.value = true;
  try {
    await api.chmod(item.value.url, mode.value, recursive.value);
    fileStore.reload = true;
    layoutStore.closeHovers();
  } catch (e) {
    $showError(e);
  } finally {
    saving.value = false;
  }
}
</script>

<style scoped>
.nv-perms__name {
  margin-bottom: 1em;
  word-break: break-all;
}
.nv-perms__grid {
  width: 100%;
  border-collapse: collapse;
  margin-bottom: 1.2em;
}
.nv-perms__grid th,
.nv-perms__grid td {
  padding: 0.45em 0.5em;
  text-align: center;
  font-weight: 500;
}
.nv-perms__grid tbody th {
  text-align: left;
}
.nv-perms__grid tbody tr + tr {
  border-top: 1px solid var(--nv-border, var(--borderPrimary));
}
.nv-perms__grid input,
.nv-perms__recursive input {
  width: 18px;
  height: 18px;
  accent-color: var(--nv-primary, #2563eb);
  cursor: pointer;
}
.nv-perms__octal {
  display: flex;
  align-items: center;
  gap: 0.75em;
}
.nv-perms__octal .input {
  width: 5.5em;
  font-family: var(--nv-font-mono, monospace);
  text-align: center;
}
.nv-perms__recursive {
  display: flex;
  align-items: center;
  gap: 0.6em;
  margin-top: 1em;
  cursor: pointer;
}
</style>
