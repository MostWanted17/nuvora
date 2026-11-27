<template>
  <div
    v-show="active"
    @click="closeHovers"
    class="overlay nuvora-sidebar-overlay"
  ></div>
  <nav
    :class="['nuvora-sidebar', { active }]"
    :aria-label="$t('nuvora.nav.main')"
  >
    <router-link
      to="/files/"
      class="nuvora-sidebar__brand"
      :aria-label="$t('nuvora.nav.myFiles', { brand })"
    >
      <nuvora-logo tagline="Cloud Workspace" />
    </router-link>

    <template v-if="isLoggedIn">
      <div v-if="user.perm.create && isListing" class="nuvora-sidebar__cta">
        <button class="nv-btn nv-btn--primary nv-btn--block" @click="upload">
          <Upload :size="18" aria-hidden="true" />
          <span>{{ $t("nuvora.sidebar.upload") }}</span>
        </button>
        <div class="nuvora-sidebar__cta-row">
          <button
            class="nv-btn nv-btn--outline"
            @click="showHover('newDir')"
            :title="$t('sidebar.newFolder')"
          >
            <FolderPlus :size="17" aria-hidden="true" />
            <span>{{ $t("sidebar.newFolder") }}</span>
          </button>
          <button
            class="nv-btn nv-btn--outline nv-btn--icon"
            @click="showHover('newFile')"
            :aria-label="$t('sidebar.newFile')"
            :title="$t('sidebar.newFile')"
          >
            <FilePlus :size="17" aria-hidden="true" />
          </button>
        </div>
      </div>

      <div class="nuvora-sidebar__nav">
        <button
          class="action nuvora-nav-item"
          :class="{ 'is-active': $route.path.startsWith('/files') }"
          @click="go('/files')"
        >
          <FolderOpen :size="19" aria-hidden="true" />
          <span>{{ $t("sidebar.myFiles") }}</span>
        </button>
        <button
          class="action nuvora-nav-item"
          :class="{ 'is-active': $route.path === '/recentes' }"
          @click="go('/recentes')"
        >
          <Clock :size="19" aria-hidden="true" />
          <span>{{ $t("nuvora.sidebar.recent") }}</span>
        </button>
        <button
          class="action nuvora-nav-item"
          :class="{ 'is-active': $route.path === '/estrela' }"
          @click="go('/estrela')"
        >
          <Star :size="19" aria-hidden="true" />
          <span>{{ $t("nuvora.sidebar.starred") }}</span>
        </button>
        <button
          v-if="user.perm.share"
          class="action nuvora-nav-item"
          :class="{ 'is-active': $route.path.startsWith('/settings/shares') }"
          @click="go('/settings/shares')"
        >
          <Share2 :size="19" aria-hidden="true" />
          <span>{{ $t("nuvora.sidebar.shared") }}</span>
        </button>
        <button
          v-if="user.perm.delete"
          class="action nuvora-nav-item"
          :class="{ 'is-active': $route.path === '/lixo' }"
          @click="go('/lixo')"
        >
          <Trash2 :size="19" aria-hidden="true" />
          <span>{{ $t("nuvora.sidebar.trash") }}</span>
        </button>
      </div>

      <div class="nuvora-sidebar__spacer"></div>

      <div class="nuvora-storage" v-if="isFiles && !disableUsedPercentage">
        <div class="nuvora-storage__heading">
          <span
            ><HardDrive :size="15" aria-hidden="true" />
            {{ $t("nuvora.sidebar.storage") }}</span
          >
          <strong>{{ usage.usedPercentage }}%</strong>
        </div>
        <progress-bar :val="usage.usedPercentage" size="small"></progress-bar>
        <small>{{
          $t("nuvora.sidebar.usage", { used: usage.used, total: usage.total })
        }}</small>
      </div>

      <div class="nuvora-sidebar__nav nuvora-sidebar__nav--bottom">
        <button
          class="action nuvora-nav-item"
          :class="{
            'is-active':
              $route.path.startsWith('/settings') &&
              !$route.path.startsWith('/settings/shares'),
          }"
          @click="
            go(user.perm.admin ? '/settings/global' : '/settings/profile')
          "
        >
          <Settings :size="19" aria-hidden="true" />
          <span>{{ $t("sidebar.settings") }}</span>
        </button>
        <button class="action nuvora-nav-item" @click="help">
          <CircleHelp :size="19" aria-hidden="true" />
          <span>{{ $t("sidebar.help") }}</span>
        </button>
      </div>

      <div class="nuvora-user">
        <button
          class="nuvora-user__main"
          @click="go('/settings/profile')"
          :title="user.username"
        >
          <span class="nuvora-user__avatar">{{
            user.username?.charAt(0)?.toUpperCase()
          }}</span>
          <span class="nuvora-user__details">
            <strong>{{ user.username }}</strong>
            <small>{{
              user.perm.admin ? $t("nuvora.role.admin") : $t("nuvora.role.user")
            }}</small>
          </span>
        </button>
        <button
          v-if="canLogout"
          @click="logout"
          class="nuvora-user__logout"
          id="logout"
          :aria-label="$t('sidebar.logout')"
          :title="$t('sidebar.logout')"
        >
          <LogOut :size="18" aria-hidden="true" />
        </button>
      </div>
    </template>

    <template v-else>
      <div class="nuvora-sidebar__nav">
        <router-link
          v-if="!hideLoginButton"
          class="action nuvora-nav-item"
          to="/login"
        >
          <LogIn :size="19" aria-hidden="true" />
          <span>{{ $t("sidebar.login") }}</span>
        </router-link>
        <router-link v-if="signup" class="action nuvora-nav-item" to="/login">
          <UserPlus :size="19" aria-hidden="true" />
          <span>{{ $t("sidebar.signup") }}</span>
        </router-link>
      </div>
      <div class="nuvora-sidebar__spacer"></div>
    </template>

    <div class="nuvora-sidebar__footer">
      {{ brand }} <span>{{ version }}</span>
    </div>
  </nav>
</template>

<script>
import { reactive } from "vue";
import { mapActions, mapState } from "pinia";
import { useAuthStore } from "@/stores/auth";
import { useFileStore } from "@/stores/file";
import { useLayoutStore } from "@/stores/layout";
import {
  CircleHelp,
  Clock,
  FilePlus,
  FolderOpen,
  FolderPlus,
  HardDrive,
  LogIn,
  LogOut,
  Settings,
  Share2,
  Star,
  Trash2,
  Upload,
  UserPlus,
} from "lucide-vue-next";

import * as auth from "@/utils/auth";
import {
  name,
  version,
  signup,
  hideLoginButton,
  disableUsedPercentage,
  noAuth,
  logoutPage,
  loginPage,
} from "@/utils/constants";
import { files as api } from "@/api";
import ProgressBar from "@/components/ProgressBar.vue";
import NuvoraLogo from "@/components/NuvoraLogo.vue";
import { formatSize } from "@/utils/format";

const USAGE_DEFAULT = { used: "0 B", total: "0 B", usedPercentage: 0 };

export default {
  name: "sidebar",
  setup() {
    const usage = reactive({ ...USAGE_DEFAULT });
    return { usage, usageAbortController: new AbortController() };
  },
  components: {
    ProgressBar,
    NuvoraLogo,
    CircleHelp,
    Clock,
    Star,
    Trash2,
    FilePlus,
    FolderOpen,
    FolderPlus,
    HardDrive,
    LogIn,
    LogOut,
    Settings,
    Share2,
    Upload,
    UserPlus,
  },
  inject: ["$showError"],
  computed: {
    ...mapState(useAuthStore, ["user", "isLoggedIn"]),
    ...mapState(useFileStore, ["isFiles", "isListing", "reload"]),
    ...mapState(useLayoutStore, ["currentPromptName"]),
    active() {
      return this.currentPromptName === "sidebar";
    },
    brand: () => name,
    signup: () => signup,
    hideLoginButton: () => hideLoginButton,
    version: () => version,
    disableUsedPercentage: () => disableUsedPercentage,
    canLogout: () => !noAuth && (loginPage || logoutPage !== "/login"),
  },
  methods: {
    ...mapActions(useLayoutStore, ["closeHovers", "showHover"]),
    abortOngoingFetchUsage() {
      this.usageAbortController.abort();
    },
    async fetchUsage() {
      const path = this.$route.path.endsWith("/")
        ? this.$route.path
        : this.$route.path + "/";
      let usageStats = USAGE_DEFAULT;
      if (this.disableUsedPercentage) {
        return Object.assign(this.usage, usageStats);
      }
      try {
        this.abortOngoingFetchUsage();
        this.usageAbortController = new AbortController();
        const usage = await api.usage(path, this.usageAbortController.signal);
        usageStats = {
          used: formatSize(usage.used),
          total: formatSize(usage.total),
          usedPercentage: Math.round((usage.used / usage.total) * 100),
        };
      } finally {
        return Object.assign(this.usage, usageStats);
      }
    },
    go(path) {
      this.$router.push({ path });
      this.closeHovers();
    },
    upload() {
      this.closeHovers();
      if (
        typeof window.DataTransferItem !== "undefined" &&
        typeof DataTransferItem.prototype.webkitGetAsEntry !== "undefined"
      ) {
        this.showHover("upload");
      } else {
        document.getElementById("upload-input")?.click();
      }
    },
    help() {
      this.showHover("help");
    },
    logout: auth.logout,
  },
  watch: {
    $route: {
      handler(to) {
        if (to.path.includes("/files")) {
          this.fetchUsage();
        }
      },
      immediate: true,
    },
  },
  unmounted() {
    this.abortOngoingFetchUsage();
  },
};
</script>
