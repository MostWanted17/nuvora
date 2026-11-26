# nuvora rules

Rules management utility

## Synopsis

On each subcommand you'll have available at least two flags:
"username" and "id". You must either set only one of them
or none. If you set one of them, the command will apply to
an user, otherwise it will be applied to the global set or
rules.

## Options

```
  -h, --help              help for rules
  -i, --id uint           id of user to which the rules apply
  -u, --username string   username of user to which the rules apply
```

## Options inherited from parent commands

```
  -c, --config string     config file path
  -d, --database string   database path (default "./nuvora.db")
```

## See Also

* [nuvora](nuvora.md)	 - NUVORA — gestão de ficheiros na nuvem
* [nuvora rules add](nuvora-rules-add.md)	 - Add a global rule or user rule
* [nuvora rules ls](nuvora-rules-ls.md)	 - List global rules or user specific rules
* [nuvora rules rm](nuvora-rules-rm.md)	 - Remove a global rule or user rule

