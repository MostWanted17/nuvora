// Editor Ace sem CDN externa: a NUVORA empacota só os modos de linguagem mais
// usados (e os respectivos snippets) e todos os temas que as definições
// oferecem. Antes eram empacotados os ~500 módulos do Ace (27 MB).
// Ficheiros de linguagens fora da lista abrem como texto simples.
//
// Para acrescentar uma linguagem, junte o nome do modo Ace às duas listas
// (import.meta.glob só aceita texto literal).
import ace from "ace-builds";
import modelist from "ace-builds/src-noconflict/ext-modelist";

type Loaders = Record<string, () => Promise<unknown>>;

const modes: Loaders = import.meta.glob(
  "/node_modules/ace-builds/src-noconflict/mode-{text,plain_text,markdown,json,json5,yaml,toml,ini,properties,html,xml,svg,css,scss,less,sass,javascript,typescript,tsx,jsx,vue,golang,python,ruby,php,java,kotlin,c_cpp,csharp,rust,swift,sh,powershell,batchfile,sql,pgsql,mysql,dockerfile,makefile,nginx,apache_conf,lua,perl,r,latex,diff,gitignore,csv,tsv,graphqlschema,protobuf,terraform}.js"
);
const snippets: Loaders = import.meta.glob(
  "/node_modules/ace-builds/src-noconflict/snippets/{text,plain_text,markdown,json,json5,yaml,toml,ini,properties,html,xml,svg,css,scss,less,sass,javascript,typescript,tsx,jsx,vue,golang,python,ruby,php,java,kotlin,c_cpp,csharp,rust,swift,sh,powershell,batchfile,sql,pgsql,mysql,dockerfile,makefile,nginx,apache_conf,lua,perl,r,latex,diff,gitignore,csv,tsv,graphqlschema,protobuf,terraform}.js"
);
const themes: Loaders = import.meta.glob(
  "/node_modules/ace-builds/src-noconflict/theme-*.js"
);

const baseName = (file: string) =>
  file.slice(file.lastIndexOf("/") + 1, -".js".length);

const available = new Set<string>();

for (const [file, load] of Object.entries(modes)) {
  const name = "ace/mode/" + baseName(file).replace(/^mode-/, "");
  available.add(name);
  ace.config.setModuleLoader(name, load);
}
for (const [file, load] of Object.entries(snippets)) {
  ace.config.setModuleLoader("ace/snippets/" + baseName(file), load);
}
for (const [file, load] of Object.entries(themes)) {
  ace.config.setModuleLoader(
    "ace/theme/" + baseName(file).replace(/^theme-/, ""),
    load
  );
}

/** Ace mode for a file name, or plain text when the language is not bundled. */
export function modeForPath(name: string): string {
  const mode = modelist.getModeForPath(name).mode;
  return available.has(mode) ? mode : "ace/mode/text";
}
