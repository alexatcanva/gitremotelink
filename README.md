# gitremotelink

`gitremotelink` uses [clawdybackride] to capture a github permalink to your 
current vscode selection and prints it. 

# usage 

1. Have claude code vscode extension installed
2. Select something, then in your terminal:
```
go run github.com/alexatcanva/gitremotelink@latest
```

```
go run github.com/alexatcanva/gitremotelink@latest -h
Usage of gitremotelink:
  -main
        link to the repo's default branch (main/master) instead of the current commit SHA
```

[clawdybackride]: https://github.com/alexbathome/clawdybackride