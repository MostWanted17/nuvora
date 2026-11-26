# nuvora completion fish

Generate the autocompletion script for fish

## Synopsis

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	nuvora completion fish | source

To load completions for every new session, execute once:

	nuvora completion fish > ~/.config/fish/completions/nuvora.fish

You will need to start a new shell for this setup to take effect.


```
nuvora completion fish [flags]
```

## Options

```
  -h, --help              help for fish
      --no-descriptions   disable completion descriptions
```

## Options inherited from parent commands

```
  -c, --config string     config file path
  -d, --database string   database path (default "./nuvora.db")
```

## See Also

* [nuvora completion](nuvora-completion.md)	 - Generate the autocompletion script for the specified shell

