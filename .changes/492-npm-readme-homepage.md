## Fixed

- The published `9routerx` npm package now includes a README that npmjs.com can render, with links to the product site, installation guide, Docker guide, GitHub repository, and yanstd.dev. The generated package `homepage` is `https://9routerx.yanstd.dev`; `repository` still points at GitHub.

## Verification

- Assembled the wrapper the same way `.github/workflows/npm-publish.yml` does, then `npm pack --dry-run`: tarball contains `README.md`, `package.json`, and `bin/launcher.js`.
- Packed `package.json` has `"homepage": "https://9routerx.yanstd.dev"` and `"repository.url": "git+https://github.com/yanstd888/9routerx.git"`.
- `actionlint@v1.7.12` on `npm-publish.yml` exited 0.
