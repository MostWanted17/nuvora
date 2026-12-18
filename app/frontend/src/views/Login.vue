<template>
  <div id="login" :class="{ recaptcha: recaptcha }">
    <form @submit="submit">
      <img :src="logoURL" :alt="name" />
      <h1>{{ name }}</h1>
      <p class="login-subtitle">
        {{
          otpStep
            ? t(
                useRecovery
                  ? "nuvora.twoFactor.loginRecoveryHint"
                  : "nuvora.twoFactor.loginHint"
              )
            : createMode
              ? t("nuvora.login.createSubtitle")
              : t("nuvora.login.subtitle")
        }}
      </p>
      <p v-if="reason != null" class="logout-message">
        {{ t(`login.logout_reasons.${reason}`) }}
      </p>
      <div v-if="error !== ''" class="wrong">{{ error }}</div>

      <input
        v-if="otpStep"
        ref="otpInput"
        class="input input--block"
        type="text"
        autocapitalize="off"
        spellcheck="false"
        :autocomplete="useRecovery ? 'off' : 'one-time-code'"
        :inputmode="useRecovery ? 'text' : 'numeric'"
        v-model="otp"
        :placeholder="codeLabel"
        :aria-label="codeLabel"
      />
      <input
        v-if="!otpStep"
        autofocus
        class="input input--block"
        type="text"
        autocapitalize="off"
        v-model="username"
        :placeholder="t('login.username')"
      />
      <input
        v-if="!otpStep"
        class="input input--block"
        type="password"
        v-model="password"
        :placeholder="t('login.password')"
      />
      <input
        class="input input--block"
        v-if="createMode"
        type="password"
        v-model="passwordConfirm"
        :placeholder="t('login.passwordConfirm')"
      />

      <div v-if="recaptcha" v-show="!otpStep" id="recaptcha"></div>
      <input
        class="button button--block"
        type="submit"
        :value="createMode ? t('login.signup') : t('login.submit')"
      />

      <template v-if="otpStep">
        <p class="login-link" @click="toggleRecovery">
          {{
            t(
              useRecovery
                ? "nuvora.twoFactor.useApp"
                : "nuvora.twoFactor.useRecovery"
            )
          }}
        </p>
        <p class="login-link" @click="restart">
          {{ t("nuvora.twoFactor.back") }}
        </p>
      </template>
      <p @click="toggleMode" v-else-if="signup">
        {{ createMode ? t("login.loginInstead") : t("login.createAnAccount") }}
      </p>
    </form>
  </div>
</template>

<script setup lang="ts">
import { StatusError } from "@/api/utils";
import * as auth from "@/utils/auth";
import { required as setupRequired } from "@/api/setup";
import {
  name,
  logoURL,
  recaptcha,
  recaptchaKey,
  signup,
} from "@/utils/constants";
import { computed, inject, nextTick, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";

// Define refs
const createMode = ref<boolean>(false);
const error = ref<string>("");
const username = ref<string>("");
const password = ref<string>("");
const passwordConfirm = ref<string>("");
// Segundo passo: só aparece a quem activou a verificação em dois passos.
const otpStep = ref<boolean>(false);
const otp = ref<string>("");
const useRecovery = ref<boolean>(false);
const otpInput = ref<HTMLInputElement | null>(null);

const route = useRoute();
const router = useRouter();
const { t } = useI18n({});
// Define functions
const toggleMode = () => (createMode.value = !createMode.value);

const codeLabel = computed(() =>
  t(
    useRecovery.value
      ? "nuvora.twoFactor.recoveryCode"
      : "nuvora.twoFactor.code"
  )
);

const askCode = async () => {
  otpStep.value = true;
  otp.value = "";
  await nextTick();
  otpInput.value?.focus();
};

const toggleRecovery = () => {
  useRecovery.value = !useRecovery.value;
  error.value = "";
  askCode();
};

const restart = () => {
  otpStep.value = useRecovery.value = false;
  otp.value = password.value = error.value = "";
};

const $showError = inject<IToastError>("$showError")!;

const reason = route.query["logout-reason"] ?? null;

const submit = async (event: Event) => {
  event.preventDefault();
  event.stopPropagation();

  const redirect = (route.query.redirect || "/files/") as string;

  if (otpStep.value && otp.value.trim() === "") return;

  let captcha = "";
  if (recaptcha) {
    captcha = window.grecaptcha.getResponse();

    if (captcha === "") {
      error.value = t("login.wrongCredentials");
      return;
    }
  }

  if (createMode.value) {
    if (password.value !== passwordConfirm.value) {
      error.value = t("login.passwordsDontMatch");
      return;
    }
  }

  try {
    if (createMode.value) {
      await auth.signup(username.value, password.value);
    }

    await auth.login(username.value, password.value, captcha, otp.value);
    router.push({ path: redirect });
  } catch (e: any) {
    // Cada resposta do reCAPTCHA só serve para um pedido.
    if (recaptcha) window.grecaptcha.reset();

    // console.error(e);
    if (e instanceof StatusError) {
      if (e.status === 401 && e.message === auth.OTP_REQUIRED) {
        error.value = "";
        await askCode();
      } else if (e.status === 403 && otpStep.value) {
        error.value = t("nuvora.twoFactor.wrongCode");
        await askCode();
      } else if (e.status === 409) {
        error.value = t("login.usernameTaken");
      } else if (e.status === 403) {
        error.value = t("login.wrongCredentials");
      } else if (e.status === 429) {
        error.value = t("login.tooManyAttempts");
      } else if (e.status === 400) {
        const match = e.message.match(/minimum length is (\d+)/);
        if (match) {
          error.value = t("login.passwordTooShort", { min: match[1] });
        } else {
          error.value = e.message;
        }
      } else {
        $showError(e);
      }
    }
  }
};

// Run hooks
onMounted(async () => {
  // Primeiro arranque: ainda não há administrador, mostrar a configuração.
  if (await setupRequired()) {
    router.replace({ path: "/setup" });
    return;
  }

  if (!recaptcha) return;

  window.grecaptcha.ready(function () {
    window.grecaptcha.render("recaptcha", {
      sitekey: recaptchaKey,
    });
  });
});
</script>
