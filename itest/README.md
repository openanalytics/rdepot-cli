
## Manual Integration Test

prepare test package skeleton:

```bash
R -q -e 'oaPackages::createPackageSkeleton("testpkg")'
```

set `RDEPOT_HOST` to the test server (backend)
create a token in the UI and set `RDEPOT_TOKEN` to `username:token`

```bash
export RDEPOT_TOKEN=username:token
export RDEPOT_HOST=https://rdepot.example.com
```

```bash
rm testpkg_*.tar.gz
sed -i "s/Version.*/Version: 0.0.$(date +%s)/" testpkg/DESCRIPTION
R CMD build testpkg
go run .. packages submit -f testpkg_*.tar.gz \
    --repo=test \
    --notes="**Info**: rdepot-cli manual integration test performed at $(date +%s)"
```

### Binary

```bash
rm testpkg_*.tar.gz
sed -i "s/Version.*/Version: 0.0.$(date +%s)/" testpkg/DESCRIPTION
R CMD INSTALL --build testpkg
go run .. packages submit -f testpkg_*.tar.gz \
    --repo=test \
    --notes="**Info**: rdepot-cli **binary** manual integration test performed at $(date +%s)" \
    --binary \
    --rver="4.4.1" \
    --arch=x86_64 \
    --dist=jammy
```

