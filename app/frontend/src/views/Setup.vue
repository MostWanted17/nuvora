<template>
  <div id="login" class="nv-setup">
    <form @submit.prevent="submit" novalidate>
      <img :src="logoURL" :alt="name" />
      <h1>{{ t("nuvora.setup.welcome", { name }) }}</h1>
      <p class="login-subtitle">
        {{ t("nuvora.setup.intro") }}
      </p>

      <div v-if="error !== ''" class="wrong" role="alert">{{ error }}</div>

      <label class="nv-setup__label" for="setup-code">
        {{ t("nuvora.setup.code") }}
      </label>
      <input
        id="setup-code"
        autofocus
        class="input input--block nv-setup__code"
        type="text"
        autocapitalize="characters"
        autocomplete="off"
        spellcheck="false"
        v-model="code"
        placeholder="XXXX-XXXX-XXXX"
      />
      <p class="nv-setup__hint">
        {{ t("nuvora.setup.codeHint") }}
        <code>docker compose logs nuvora</code>
      </p>

      <label class="nv-setup__label" for="setup-user">
        {{ t("nuvora.setup.username") }}
      </label>
      <input
        id="setup-user"
        class="input input--block"
        type="text"
        autocapitalize="off"
        autocomplete="username"
        v-model="username"
      />

      <label class="nv-setup__label" for="setup-pass">{{
        t("nuvora.setup.password")
      }}</label>
      <input
        id="setup-pass"
        class="input input--block"
        type="password"
        autocomplete="new-password"
        v-model="password"
      />
      <label class="nv-setup__label" for="setup-pass2">
        {{ t("nuvora.setup.confirm") }}
      </label>
      <input
        id="setup-pass2"
        class="input input--block"
        type="password"
        autocomplete="new-password"
        v-model="passwordConfirm"
      />

      <input
        class="button button--block"
        type="submit"
        :disabled="busy"
        :value="busy ? t('nuvora.setup.busy') : t('nuvora.setup.submit')"
      />
    </form>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { StatusError } from "@/api/utils";
import * as setup from "@/api/setup";
import { parseToken } from "@/utils/auth";
import { logoURL, name } from "@/utils/constants";

const router = useRouter();
const { t } = useI18n();

const code = ref("");
const username = ref("admin");
const password = ref("");
const passwordConfirm = ref("");
const error = ref("");
const busy = ref(false);

onMounted(async () => {
  // Já existe um administrador: este ecrã deixa de fazer sentido.
  if (!(await setup.required())) {
    router.replace({ path: "/login" });
  }
});

async function submit() {
  error.value = "";
  if (code.value.trim() === "") {
    error.value = t("nuvora.setup.errCode");
    return;
  }
  if (username.value.trim() === "") {
    error.value = t("nuvora.setup.errUser");
    return;
  }
  if (password.value !== passwordConfirm.value) {
    error.value = t("nuvora.setup.errMatch");
    return;
  }

  busy.value = true;
  try {
    const token = await setup.createAdmin(
      code.value,
      username.value.trim(),
      password.value
    );
    parseToken(token);
    router.replace({ path: "/files/" });
  } catch (e) {
    if (e instanceof StatusError) {
      if (e.status === 403) {
        error.value = t("nuvora.setup.errInvalidCode");
      } else if (e.status === 400) {
        const match = e.message.match(/minimum length is (\d+)/);
        error.value = match
          ? t("nuvora.setup.errLength", { n: match[1] })
          : t("nuvora.setup.errData");
      } else if (e.status === 404 || e.status === 409) {
        router.replace({ path: "/login" });
        return;
      } else {
        error.value = t("nuvora.setup.errFailed");
      }
    } else {
      error.value = t("nuvora.setup.errNetwork");
    }
  } finally {
    busy.value = false;
  }
}
</script>
