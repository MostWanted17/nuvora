<template>
  <div id="login" class="nv-setup">
    <form @submit.prevent="submit" novalidate>
      <img :src="logoURL" :alt="name" />
      <h1>Bem-vindo à {{ name }}</h1>
      <p class="login-subtitle">
        Crie a conta de administrador para começar. Só é possível fazê-lo uma
        vez.
      </p>

      <div v-if="error !== ''" class="wrong" role="alert">{{ error }}</div>

      <label class="nv-setup__label" for="setup-code">
        Código de configuração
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
        Está nos registos do servidor, por exemplo:
        <code>docker compose logs nuvora</code>
      </p>

      <label class="nv-setup__label" for="setup-user">
        Nome de utilizador
      </label>
      <input
        id="setup-user"
        class="input input--block"
        type="text"
        autocapitalize="off"
        autocomplete="username"
        v-model="username"
      />

      <label class="nv-setup__label" for="setup-pass">Palavra-passe</label>
      <input
        id="setup-pass"
        class="input input--block"
        type="password"
        autocomplete="new-password"
        v-model="password"
      />
      <label class="nv-setup__label" for="setup-pass2">
        Confirmar palavra-passe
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
        :value="busy ? 'A criar…' : 'Criar administrador'"
      />
    </form>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { StatusError } from "@/api/utils";
import * as setup from "@/api/setup";
import { parseToken } from "@/utils/auth";
import { logoURL, name } from "@/utils/constants";

const router = useRouter();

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
    error.value = "Introduza o código de configuração.";
    return;
  }
  if (username.value.trim() === "") {
    error.value = "Introduza um nome de utilizador.";
    return;
  }
  if (password.value !== passwordConfirm.value) {
    error.value = "As palavras-passe não coincidem.";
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
        error.value = "Código de configuração inválido.";
      } else if (e.status === 400) {
        const match = e.message.match(/minimum length is (\d+)/);
        error.value = match
          ? `A palavra-passe tem de ter pelo menos ${match[1]} caracteres.`
          : "Dados inválidos. Verifique o nome e a palavra-passe.";
      } else if (e.status === 404 || e.status === 409) {
        router.replace({ path: "/login" });
        return;
      } else {
        error.value =
          "Não foi possível criar o administrador. Tente novamente.";
      }
    } else {
      error.value = "Sem ligação ao servidor. Tente novamente.";
    }
  } finally {
    busy.value = false;
  }
}
</script>
