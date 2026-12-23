# AUR: lmon-bin

`lmon-bin` is the prebuilt Linux package (`x86_64`, `aarch64`). Source files:

- `lmon-bin/PKGBUILD`
- `lmon-bin/.SRCINFO`

## Publish

AUR requires an AUR account and an SSH key registered in the AUR profile:

```sh
# 1) add your SSH public key to https://aur.archlinux.org/account/
git clone ssh://aur@aur.archlinux.org/lmon-bin.git
cp packaging/aur/lmon-bin/PKGBUILD packaging/aur/lmon-bin/.SRCINFO lmon-bin/
cd lmon-bin
git add PKGBUILD .SRCINFO
git commit -m "Initial import: lmon-bin 1.57.3"
git push
```

Before pushing, in an Arch environment:

```sh
makepkg --printsrcinfo > .SRCINFO
makepkg -si
```

The local Mac has no AUR SSH key: `ssh -T aur@aur.archlinux.org` returns
`Permission denied (publickey)`. AUR RPC says the `lmon-bin` name is free.
