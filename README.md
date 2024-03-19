# cf-pages-manager

The missing Cloudflare Pages deployment delete button.

## Installation

To install the program [Go](https://go.dev) is required.

After installing Go, the program can be installed by running:

```sh
go install github.com/hougesen/cf-pages-manager@latest
```

The program can now be run by either calling the program directly (Most likely `$HOME/go/bin/cf-pages-manager`) or by setting up a path to the go install path in your `.bashrc` and calling the name of the program (`cf-pages-manager`).

```sh
# .bashrc
export PATH=${PATH}:$(go env GOPATH)/bin
```

## Usage

A [Cloudflare api token] is needed to run the program.

The token must have the following permissions :

| Entity  | Name             | Value | Reason                                                                                                                    |
| ------- | ---------------- | ----- | ------------------------------------------------------------------------------------------------------------------------- |
| Account | Cloudflare Pages | Edit  | Edit is required to delete a deployment                                                                                   |
| Account | Account Settings | Read  | Used to read which account the token has access to. This permission might be replaceable with a more specific permission. |

After that simply run the script.

```sh
cf-pages-manager
```
