<template>
  <form class="card" @submit.prevent="submit">
    <div class="card-title">
      <h2>{{ t("nuvora.twoFactor.title") }}</h2>
    </div>

    <div class="card-content" v-if="step === 'codes'">
      <h3>{{ t("nuvora.twoFactor.saveCodes") }}</h3>
      <p>{{ t("nuvora.twoFactor.saveCodesHint") }}</p>
      <pre class="two-factor__codes">{{ codes.join("\n") }}</pre>
    </div>

    <div class="card-content" v-else-if="step === 'scan'">
      <p>{{ t("nuvora.twoFactor.scan") }}</p>
      <div class="two-factor__qr">
        <qrcode-vue :value="uri" :size="200" :margin="2" level="M"></qrcode-vue>
      </div>
      <p class="small">{{ t("nuvora.twoFactor.manual") }}</p>
      <p>
        <code class="two-factor__secret">{{ groupedSecret }}</code>
      </p>
      <input
        class="input input--block"
        type="text"
        inputmode="numeric"
        autocomplete="one-time-code"
        v-model="code"
        :placeholder="t('nuvora.twoFactor.code')"
        :aria-label="t('nuvora.twoFactor.code')"
      />
    </div>

    <div class="card-content" v-else>
      <p>
        {{
          enabled
            ? t("nuvora.twoFactor.on", { n: recoveryLeft })
            : t("nuvora.twoFactor.intro")
        }}
      </p>
      <input
        class="input input--block"
        type="password"
        autocomplete="current-password"
        v-model="password"
        :placeholder="t('settings.currentPassword')"
        :aria-label="t('settings.currentPassword')"
      />
      <input
        v-if="enabled"
        class="input input--block"
        type="text"
        autocapitalize="off"
        autocomplete="one-time-code"
        v-model="code"
        :placeholder="t('nuvora.twoFactor.codeOrRecovery')"
        :aria-label="t('nuvora.twoFactor.codeOrRecovery')"
      />
    </div>

    <div class="card-action">
      <button
        v-if="step === 'scan'"
        type="button"
        class="button button--flat button--grey"
        @click="reset"
      >
        {{ t("buttons.cancel") }}
      </button>
      <button
        v-if="step === 'codes'"
        type="button"
        class="button button--flat button--grey"
        @click="copyCodes"
      >
        {{ t("nuvora.twoFactor.copy") }}
      </button>
      <input
        class="button button--flat"
        :class="{ 'button--red': step === 'idle' && enabled }"
        type="submit"
        name="submitTwoFactor"
        :disabled="busy || !ready"
        :value="submitLabel"
      />
    </div>
  </form>
</template>

<script setup lang="ts">
import { twoFactor as api } from "@/api";
import { StatusError } from "@/api/utils";
import { parseToken } from "@/utils/auth";
import { copy } from "@/utils/clipboard";
import QrcodeVue from "qrcode.vue";
import { computed, inject, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";

const { t } = useI18n();

const $showSuccess = inject<IToastSuccess>("$showSuccess")!;
const $showError = inject<IToastError>("$showError")!;

const step = ref<"idle" | "scan" | "codes">("idle");
const enabled = ref<boolean>(false);
const recoveryLeft = ref<number>(0);
const busy = ref<boolean>(false);
const password = ref<string>("");
const code = ref<string>("");
const secret = ref<string>("");
const uri = ref<string>("");
const codes = ref<string[]>([]);

const groupedSecret = computed(
  () => secret.value.match(/.{1,4}/g)?.join(" ") ?? ""
);

const ready = computed(() => {
  if (step.value === "codes") return true;
  if (step.value === "scan") return code.value.trim() !== "";
  return password.value !== "" && (!enabled.value || code.value.trim() !== "");
});

const submitLabel = computed(() => {
  if (step.value === "codes") return t("nuvora.twoFactor.saved");
  if (step.value === "scan") return t("nuvora.twoFactor.enable");
  return enabled.value
    ? t("nuvora.twoFactor.disable")
    : t("nuvora.twoFactor.next");
});

const reset = () => {
  step.value = "idle";
  password.value = code.value = secret.value = uri.value = "";
  codes.value = [];
};

const refresh = async () => {
  const status = await api.status();
  enabled.value = status.enabled;
  recoveryLeft.value = status.recoveryLeft;
};

const copyCodes = async () => {
  try {
    await copy({ text: codes.value.join("\n") });
    $showSuccess(t("nuvora.twoFactor.copied"));
  } catch (e: any) {
    $showError(e);
  }
};

const forbiddenMessage = () => {
  if (step.value === "scan") return t("nuvora.twoFactor.wrongCode");
  return enabled.value
    ? t("nuvora.twoFactor.wrongPasswordOrCode")
    : t("nuvora.twoFactor.wrongPassword");
};

const run = async () => {
  if (step.value === "codes") {
    reset();
    await refresh();
  } else if (step.value === "scan") {
    const result = await api.enable(code.value);
    codes.value = result.recoveryCodes;
    step.value = "codes";
    password.value = code.value = secret.value = uri.value = "";
    parseToken(result.token);
    $showSuccess(t("nuvora.twoFactor.enabled"));
  } else if (enabled.value) {
    await api.disable(password.value, code.value);
    reset();
    await refresh();
    $showSuccess(t("nuvora.twoFactor.disabled"));
  } else {
    const result = await api.setup(password.value);
    password.value = "";
    secret.value = result.secret;
    uri.value = result.uri;
    step.value = "scan";
  }
};

const submit = async () => {
  if (busy.value || !ready.value) return;
  busy.value = true;
  try {
    await run();
  } catch (e: any) {
    const status = e instanceof StatusError ? e.status : undefined;
    if (status === 403) {
      $showError(new Error(forbiddenMessage()));
      code.value = "";
    } else if (status === 429) {
      $showError(new Error(t("login.tooManyAttempts")));
    } else if (status === 409) {
      $showError(new Error(t("nuvora.twoFactor.expired")));
      reset();
      await refresh().catch(() => {});
    } else {
      $showError(e);
    }
  } finally {
    busy.value = false;
  }
};

onMounted(() => refresh().catch((e) => $showError(e)));
</script>

<style scoped>
.two-factor__qr {
  display: inline-block;
  padding: 8px;
  border-radius: 8px;
  background: #fff;
}

.two-factor__secret,
.two-factor__codes {
  user-select: all;
  overflow-wrap: anywhere;
}

.two-factor__codes {
  columns: 2;
  line-height: 1.8;
}
</style>
