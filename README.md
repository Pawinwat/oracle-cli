# oracle-cli

A small psql-style Oracle CLI written in Go. The binary uses a pure-Go driver; Oracle Instant Client and other runtime libraries are not needed.

## Build

Run `sh ./build-linux.sh` on Linux or `.\build-windows.ps1` in Windows PowerShell.

Both scripts require Go on `PATH` and build with `CGO_ENABLED=0`. They produce `out/oracle-cli` on Linux or `out/oracle-cli.exe` on Windows. Go source is in `cmd/oracle-cli`.

## Use

Set the password in the same terminal before connecting. In PowerShell:

```powershell
$secret = Read-Host 'Password' -AsSecureString
$env:ORACLE_PASSWORD = [System.Net.NetworkCredential]::new('', $secret).Password
.\out\oracle-cli.exe -h db.example.com -U app -d XEPDB1
```

In Bash:

```sh
read -rsp 'Password: ' ORACLE_PASSWORD
echo
export ORACLE_PASSWORD
./out/oracle-cli -h db.example.com -U app -d XEPDB1
```

Enter the password when prompted; it will not appear on screen. `ORACLE_PASSWORD` is required; the CLI itself does not prompt for a password.

To supply a literal password instead, run `$env:ORACLE_PASSWORD = 'your-password'` in PowerShell or `export ORACLE_PASSWORD='your-password'` in Bash before connecting. Replace the placeholder with your password. No CLI flag or argument accepts a password string; a literal shell command may leave it in shell history.

Other examples:

```sh
./out/oracle-cli -h db.example.com -p 1521 -U app -d XEPDB1
./out/oracle-cli -h db.example.com -U app -d XEPDB1 -c "SELECT * FROM dual;"
./out/oracle-cli -h db.example.com -U app -d XEPDB1 -f queries.sql
```

To save a query as CSV, redirect stdout (errors stay on stderr):

```sh
./out/oracle-cli -h db.example.com -U app -d XEPDB1 --csv -c "SELECT * FROM employees;" > employees.csv
```

On Windows PowerShell, use `.\out\oracle-cli.exe` in place of `./out/oracle-cli`. CSV includes column names; SQL `NULL` becomes an empty field. Use a single `SELECT` for one CSV file.

`ORACLE_USER` and `ORACLE_SERVICE` can replace `-U` and `-d`. A single positional service name can replace `-d`. Inside the prompt, enter SQL ending in `;`. Use `\q` to quit or `\help` for help. PL/SQL blocks use `/` on a line by itself.

The first version has no command history, completion, SQL*Plus commands, or password prompt. SQL errors make file and command runs exit with a nonzero status.

## Flags

| Flag | Purpose |
| --- | --- |
| `-h host` | Database host (default `localhost`) |
| `-p port` | Database port (default `1521`) |
| `-U user` | Database user (or `ORACLE_USER`) |
| `-d service` | Database service (or `ORACLE_SERVICE`; one positional service also works) |
| `-c SQL` | Run SQL and exit |
| `-f file` | Run SQL from a file and exit |
| `--csv` | Write query results as CSV |
| `--help` | Show help |

`-c` and `-f` cannot be used together. Run `./out/oracle-cli --help` to see the built-in flag list.
