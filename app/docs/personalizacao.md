# Personalização

O administrador pode mudar o nome, o logótipo, os ícones e acrescentar CSS, em
**Definições → Definições globais → Personalização**, ou pela linha de comandos:

```bash
nuvora config set --branding.name "Ficheiros da Empresa" \
  --branding.files "/branding" \
  --branding.disableExternal
```

| Opção | Efeito |
|-------|--------|
| Nome | Aparece no separador do browser, no início de sessão e na barra lateral. |
| Desactivar ligações externas | Esconde ligações para fora da NUVORA. |
| Desactivar percentagem usada | Esconde o espaço em disco na barra lateral. |
| Tema | Claro, escuro ou seguir o sistema. |
| Pasta de personalização | Pasta com `custom.css` e/ou `img/` (ver abaixo). |

## Pasta de personalização

```
branding/
  custom.css          CSS aplicado a todos os utilizadores
  img/
    logo.svg          logótipo
    icons/
      favicon.ico
      favicon.svg
      ...             mesma estrutura de frontend/public/img
```

A estrutura de `img/` tem de imitar a de
[`frontend/public/img`](../frontend/public/img). Para gerar os ícones em todos os
tamanhos pode usar o [Real Favicon Generator](https://realfavicongenerator.net/).

Com Docker, monte a pasta no contentor, por exemplo no `compose.yaml`:

```yaml
    volumes:
      - ./branding-empresa:/branding:ro
```

e use `--branding.files /branding`.

Os browsers guardam os ícones em cache; limpe a cache para ver as alterações.

Para mudar as cores, sobreponha os tokens do design system em `custom.css` (ver
`frontend/src/css/nuvora-theme.css`), por exemplo:

```css
:root { --nv-primary: #0f766e; }
```
