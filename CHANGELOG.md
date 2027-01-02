# Changelog

## [0.5.19](https://github.com/home-operations/tuppr/compare/0.5.18...0.5.19) (2027-01-02)


### Miscellaneous Chores

* **github-action:** update action home-operations/talosctl-cluster-action (v0.2.2 → v0.2.3) ([#880](https://github.com/home-operations/tuppr/issues/880)) ([2086852](https://github.com/home-operations/tuppr/commit/20868522f75e46710314b9bfc2fd9749a219f1e4))
* **github-action:** update action home-operations/talosctl-cluster-action (v0.2.3 → v0.2.4) ([#883](https://github.com/home-operations/tuppr/issues/883)) ([b666ab6](https://github.com/home-operations/tuppr/commit/b666ab6f7a6249f70edba23c5567111a4d17185d))
* **github-action:** update action jdx/mise-action (v5.7.0 → v5.7.1) ([#887](https://github.com/home-operations/tuppr/issues/887)) ([77e470d](https://github.com/home-operations/tuppr/commit/77e470d1511d8f0bb90a8bc1f66fe465d6c4c97e))
* **github-action:** update action jdx/mise-action (v5.7.1 → v5.8.0) ([#895](https://github.com/home-operations/tuppr/issues/895)) ([03bd7c9](https://github.com/home-operations/tuppr/commit/03bd7c9036d585441df16ca66fb19615d7a72af6))
* **github-action:** update action zizmorcore/zizmor-action (v0.9.2 → v0.10.0) ([#899](https://github.com/home-operations/tuppr/issues/899)) ([6ddd378](https://github.com/home-operations/tuppr/commit/6ddd378b7eef35afbd82332fb72aeef110172ecb))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.40.4 → v2.40.5) ([#881](https://github.com/home-operations/tuppr/issues/881)) ([998b4cd](https://github.com/home-operations/tuppr/commit/998b4cd8f2c1a23fef257f49ff3a422499365da0))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.40.5 → v2.41.0) ([#884](https://github.com/home-operations/tuppr/issues/884)) ([4fe2e3e](https://github.com/home-operations/tuppr/commit/4fe2e3e51e498911fe17dadd05d1edb329f18df8))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.41.0 → v2.41.1) ([#888](https://github.com/home-operations/tuppr/issues/888)) ([4e67f1e](https://github.com/home-operations/tuppr/commit/4e67f1e8277cf2b836c04037f118df3a6a98ff15))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.41.1 → v2.41.2) ([#897](https://github.com/home-operations/tuppr/issues/897)) ([7d6fe23](https://github.com/home-operations/tuppr/commit/7d6fe23687c351052c2c9991c66951a703991373))
* **go:** update module github.com/unraid/apprise-go (v0.4.2 → v0.4.3) ([#890](https://github.com/home-operations/tuppr/issues/890)) ([2c79bb3](https://github.com/home-operations/tuppr/commit/2c79bb3bb46a74c3529d8d7248c66829a179514a))
* **go:** update module k8s.io/utils (0fdc4ec → df350c7) ([#886](https://github.com/home-operations/tuppr/issues/886)) ([3a30401](https://github.com/home-operations/tuppr/commit/3a304012436b37c5480258d7151f532a55eb6359))
* **mise:** update tool github:oxc-project/oxc (0.84.0 → 0.85.0) ([#893](https://github.com/home-operations/tuppr/issues/893)) ([4db27aa](https://github.com/home-operations/tuppr/commit/4db27aa89c488bd2766dfa2007142ee81712d301))
* **mise:** update tool pnpm (12.30.1 → 12.31.0) ([#885](https://github.com/home-operations/tuppr/issues/885)) ([78acb34](https://github.com/home-operations/tuppr/commit/78acb34448a1a229039a3c99c6330f96103b2fc8))
* **mise:** update tool zizmor (1.33.1 → 1.34.0) ([#900](https://github.com/home-operations/tuppr/issues/900)) ([4fc808f](https://github.com/home-operations/tuppr/commit/4fc808ffce3f9a4202631495638c251ccc42eb37))
* **npm:** update dependency astro (7.5.3 → 7.5.4) ([#891](https://github.com/home-operations/tuppr/issues/891)) ([f9173a8](https://github.com/home-operations/tuppr/commit/f9173a8495b4a6579c963c4e83c8748f745737f5))
* **npm:** update dependency astro (7.5.4 → 7.5.5) ([#892](https://github.com/home-operations/tuppr/issues/892)) ([995f537](https://github.com/home-operations/tuppr/commit/995f5375a9e7a08539a3125abaf113c580e1491c))
* **npm:** update dependency astro (7.5.5 → 7.5.6) ([#896](https://github.com/home-operations/tuppr/issues/896)) ([d04dfa9](https://github.com/home-operations/tuppr/commit/d04dfa991a87da620abd3ee08f12a589ff1e128a))
* **npm:** update dependency astro (7.5.6 → 7.5.8) ([#898](https://github.com/home-operations/tuppr/issues/898)) ([4b85840](https://github.com/home-operations/tuppr/commit/4b8584042b5b4f2ef405e61a5e31288c2d15d0d0))
* **npm:** update dependency starlight-links-validator (0.27.2 → 0.28.1) ([#894](https://github.com/home-operations/tuppr/issues/894)) ([1cf787d](https://github.com/home-operations/tuppr/commit/1cf787d78a8be393991352fa069204f6e01a487c))

## [0.5.18](https://github.com/home-operations/tuppr/compare/0.5.17...0.5.18) (2026-12-27)


### Bug Fixes

* **controller:** stop lost changes and overlapping upgrades on suspend and reset ([#879](https://github.com/home-operations/tuppr/issues/879)) ([52a3290](https://github.com/home-operations/tuppr/commit/52a329066688bcd8202a51b7d143ae35cdd64016))
* **talosupgrade:** explain how to resolve a schematic mismatch ([#876](https://github.com/home-operations/tuppr/issues/876)) ([88d4b08](https://github.com/home-operations/tuppr/commit/88d4b0857e76c4d5ab150b31ef6a96625e75d047))
* **talosupgrade:** stop old hook Jobs before a reset starts a new run ([#682](https://github.com/home-operations/tuppr/issues/682)) ([4604510](https://github.com/home-operations/tuppr/commit/460451089bf460a0ab695b1627665c494255e7dd))


### Documentation

* complete the steps for changing a node's schematic ([#878](https://github.com/home-operations/tuppr/issues/878)) ([becdd08](https://github.com/home-operations/tuppr/commit/becdd08af1ea1834c7084655c1dd20c5771b1877))

## [0.5.17](https://github.com/home-operations/tuppr/compare/0.5.16...0.5.17) (2026-12-27)


### Bug Fixes

* **maintenance:** reject window schedules that never fire ([#872](https://github.com/home-operations/tuppr/issues/872)) ([a7bea2c](https://github.com/home-operations/tuppr/commit/a7bea2cc5843bd8ddf7dc7f3524e9b8e0aaec96d))
* **talosupgrade:** complete a node only once its kubelet is Ready ([#873](https://github.com/home-operations/tuppr/issues/873)) ([580b7e2](https://github.com/home-operations/tuppr/commit/580b7e2ff44af1e3402edf83ea85234e9fbaf5a2))
* **talosupgrade:** hold the silence before a batch disrupts its nodes ([#875](https://github.com/home-operations/tuppr/issues/875)) ([0678efb](https://github.com/home-operations/tuppr/commit/0678efb1604f1e959f73cf23eb7f27088ba433bc))
* **talosupgrade:** keep the registry port in the upgrade image ([#867](https://github.com/home-operations/tuppr/issues/867)) ([87b5954](https://github.com/home-operations/tuppr/commit/87b59548b45cb9b617b755755f1d686968c00058))


### Documentation

* fix the Rook Ceph hooks example ([#874](https://github.com/home-operations/tuppr/issues/874)) ([f60a43a](https://github.com/home-operations/tuppr/commit/f60a43a4530dbe590332d90df479f8ec2ee1cf2d))


### Miscellaneous Chores

* **container:** update image ghcr.io/siderolabs/kubelet (v1.37.3 → v1.37.4) ([#803](https://github.com/home-operations/tuppr/issues/803)) ([6b8a1af](https://github.com/home-operations/tuppr/commit/6b8a1af565be1f60a8003e8a75a77e0529b51e94))
* **container:** update image ghcr.io/siderolabs/kubelet (v1.37.4 → v1.38.0) ([#827](https://github.com/home-operations/tuppr/issues/827)) ([7b13fac](https://github.com/home-operations/tuppr/commit/7b13fac9393f3aae90830c2fa5daab99436252a7))
* **container:** update talos group ([#859](https://github.com/home-operations/tuppr/issues/859)) ([6e24103](https://github.com/home-operations/tuppr/commit/6e24103ba3ae5614f086da168e82826b170debe6))
* **container:** update talos group (v1.14.7 → v1.14.8) ([#806](https://github.com/home-operations/tuppr/issues/806)) ([77e51d8](https://github.com/home-operations/tuppr/commit/77e51d89b3fa1bf5ae45d07292d9e93276fd79ec))
* **container:** update talos group (v1.14.8 → v1.14.9) ([#853](https://github.com/home-operations/tuppr/issues/853)) ([95201fe](https://github.com/home-operations/tuppr/commit/95201fe354eaec4aa222952711261e449f969984))
* **github-action:** update action docker/github-builder (v1.21.0 → v1.22.0) ([#839](https://github.com/home-operations/tuppr/issues/839)) ([fdfd00b](https://github.com/home-operations/tuppr/commit/fdfd00bb7ac17e6ca58081922f271ed45088f995))
* **github-action:** update action googleapis/release-please-action (v5.0.0 → v5.0.2) ([#814](https://github.com/home-operations/tuppr/issues/814)) ([6707196](https://github.com/home-operations/tuppr/commit/670719637727aab3def88d44357c355e786bf244))
* **github-action:** update action googleapis/release-please-action (v5.0.2 → v5.0.3) ([#831](https://github.com/home-operations/tuppr/issues/831)) ([5fe8a9e](https://github.com/home-operations/tuppr/commit/5fe8a9e24ef727e2ba8f2b54c0b64fc89ad5a557))
* **github-action:** update action jdx/mise-action (v5.5.0 → v5.6.0) ([#812](https://github.com/home-operations/tuppr/issues/812)) ([703c5c5](https://github.com/home-operations/tuppr/commit/703c5c5bd14a2ac10e46de393a1aa6820c7b0ed3))
* **github-action:** update action jdx/mise-action (v5.6.0 → v5.6.1) ([#830](https://github.com/home-operations/tuppr/issues/830)) ([fb92761](https://github.com/home-operations/tuppr/commit/fb92761bdf5c0c3b953833046aa34352ae1e7acd))
* **github-action:** update action jdx/mise-action (v5.6.1 → v5.6.2) ([#838](https://github.com/home-operations/tuppr/issues/838)) ([da3eaeb](https://github.com/home-operations/tuppr/commit/da3eaeb3769a63f59de3827e1601515b093dec5a))
* **github-action:** update action jdx/mise-action (v5.6.2 → v5.7.0) ([#871](https://github.com/home-operations/tuppr/issues/871)) ([c6ae3b1](https://github.com/home-operations/tuppr/commit/c6ae3b19e69a37e3e559fc67602f73dc92c2e01c))
* **github-action:** update github-actions ([#792](https://github.com/home-operations/tuppr/issues/792)) ([084333b](https://github.com/home-operations/tuppr/commit/084333b8069a4d45b3da98e3bbf16bcc88628273))
* **github-action:** update github-actions ([#851](https://github.com/home-operations/tuppr/issues/851)) ([6622534](https://github.com/home-operations/tuppr/commit/6622534cb94a0e853b4da2d16712fb29793a9ef8))
* **go:** update kubernetes monorepo (v0.37.3 → v0.37.4) ([#804](https://github.com/home-operations/tuppr/issues/804)) ([a04e95c](https://github.com/home-operations/tuppr/commit/a04e95cbef3da429a174099e88a0a0c1cfb7a101))
* **go:** update module cel.dev/cel-go (v0.33.4 → v0.33.5) ([#825](https://github.com/home-operations/tuppr/issues/825)) ([062977e](https://github.com/home-operations/tuppr/commit/062977e6b62eaf4a0312c6e9ddba1d9947680fef))
* **go:** update module github.com/netresearch/go-cron (v0.19.0 → v0.20.0) ([#857](https://github.com/home-operations/tuppr/issues/857)) ([dae0650](https://github.com/home-operations/tuppr/commit/dae065082e91847e753ef8ac1993d18de9ec37f6))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.35.0 → v2.36.0) ([#800](https://github.com/home-operations/tuppr/issues/800)) ([dfedd55](https://github.com/home-operations/tuppr/commit/dfedd553ad720bc51f87b4354c1af61d5df4cb8c))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.36.0 → v2.37.0) ([#818](https://github.com/home-operations/tuppr/issues/818)) ([54f56c5](https://github.com/home-operations/tuppr/commit/54f56c5cb3a20e1654c26f89e743239f110d4c31))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.37.0 → v2.38.0) ([#823](https://github.com/home-operations/tuppr/issues/823)) ([8cbc1e5](https://github.com/home-operations/tuppr/commit/8cbc1e558fd2210d9e44a90a0915f08acfc8d4a0))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.38.0 → v2.39.0) ([#836](https://github.com/home-operations/tuppr/issues/836)) ([7e9fca0](https://github.com/home-operations/tuppr/commit/7e9fca01b48917aac48ce18fdc11b2817d53a4f3))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.39.0 → v2.39.1) ([#842](https://github.com/home-operations/tuppr/issues/842)) ([365842c](https://github.com/home-operations/tuppr/commit/365842cf88bfe8462bc06eefd5fb6b48e2ec1b37))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.39.1 → v2.40.1) ([#852](https://github.com/home-operations/tuppr/issues/852)) ([59efa6a](https://github.com/home-operations/tuppr/commit/59efa6a2e025b4e3cd15041a997b732a19b85dc9))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.40.0 → v2.40.1) ([#858](https://github.com/home-operations/tuppr/issues/858)) ([4ad1ba4](https://github.com/home-operations/tuppr/commit/4ad1ba468ca86db15cec74916b7b8feaa88e6186))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.40.1 → v2.40.2) ([#860](https://github.com/home-operations/tuppr/issues/860)) ([1581b2f](https://github.com/home-operations/tuppr/commit/1581b2f3365aad2e7f637adcc8b57b685ea46270))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.40.2 → v2.40.3) ([#868](https://github.com/home-operations/tuppr/issues/868)) ([be31f69](https://github.com/home-operations/tuppr/commit/be31f692e7079eb83dc5bdc6abde65dee1242485))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.40.3 → v2.40.4) ([#870](https://github.com/home-operations/tuppr/issues/870)) ([25534d6](https://github.com/home-operations/tuppr/commit/25534d6257aba88790f442a80d34896ff6747d89))
* **go:** update module github.com/onsi/gomega (v1.44.0 → v1.45.0) ([#801](https://github.com/home-operations/tuppr/issues/801)) ([c998770](https://github.com/home-operations/tuppr/commit/c99877029c5ce2b740ea68b73ea201945f1b3df7))
* **go:** update module github.com/onsi/gomega (v1.45.0 → v1.45.1) ([#822](https://github.com/home-operations/tuppr/issues/822)) ([e3739bd](https://github.com/home-operations/tuppr/commit/e3739bda13448f162bdb000b348d3569841ddeb9))
* **go:** update module github.com/onsi/gomega (v1.45.1 → v1.46.0) ([#829](https://github.com/home-operations/tuppr/issues/829)) ([cb38ef5](https://github.com/home-operations/tuppr/commit/cb38ef532b2a2b2a71d8da78ca9700ddeece1f51))
* **go:** update module github.com/onsi/gomega (v1.46.0 → v1.47.0) ([#837](https://github.com/home-operations/tuppr/issues/837)) ([3073a98](https://github.com/home-operations/tuppr/commit/3073a98020395d5a48b23b938764e553bff6e09f))
* **go:** update module github.com/onsi/gomega (v1.47.0 → v1.47.1) ([#843](https://github.com/home-operations/tuppr/issues/843)) ([c1d6dcc](https://github.com/home-operations/tuppr/commit/c1d6dcc6eb976f82f7909619647af573a40c889e))
* **go:** update module github.com/onsi/gomega (v1.47.1 → v1.47.2) ([#849](https://github.com/home-operations/tuppr/issues/849)) ([430790b](https://github.com/home-operations/tuppr/commit/430790b94497387cae4e15900389d5546c56e47e))
* **go:** update module github.com/onsi/gomega (v1.47.2 → v1.47.3) ([#854](https://github.com/home-operations/tuppr/issues/854)) ([74fc665](https://github.com/home-operations/tuppr/commit/74fc665b1d1cc5f87fabfda466880920166129b1))
* **go:** update module github.com/onsi/gomega (v1.47.3 → v1.47.4) ([#861](https://github.com/home-operations/tuppr/issues/861)) ([0c90ff3](https://github.com/home-operations/tuppr/commit/0c90ff3b600cddf8cfec80f0eb366c76040b68c4))
* **go:** update module github.com/onsi/gomega (v1.47.4 → v1.47.5) ([#869](https://github.com/home-operations/tuppr/issues/869)) ([3645640](https://github.com/home-operations/tuppr/commit/3645640782b4012ea5152a67d6eefba1d3fe7430))
* **go:** update module github.com/unraid/apprise-go (v0.4.1 → v0.4.2) ([#850](https://github.com/home-operations/tuppr/issues/850)) ([7fc0f19](https://github.com/home-operations/tuppr/commit/7fc0f1901c4a11fc5fa3a527c230081200e320f0))
* **go:** update module google.golang.org/grpc (v1.85.0 → v1.85.1) ([#807](https://github.com/home-operations/tuppr/issues/807)) ([d3dfc51](https://github.com/home-operations/tuppr/commit/d3dfc51d53490c814d78bc8c6cc1605036d9485b))
* **go:** update module google.golang.org/grpc (v1.85.1 → v1.86.0) ([#819](https://github.com/home-operations/tuppr/issues/819)) ([e112315](https://github.com/home-operations/tuppr/commit/e1123158a3266cbbf2b275da7f5a9bd3be32396c))
* **go:** update module k8s.io/utils (229abab → 0fdc4ec) ([#805](https://github.com/home-operations/tuppr/issues/805)) ([a362f05](https://github.com/home-operations/tuppr/commit/a362f05005825b05f6fcc7cdc5a1cd84213c9c5d))
* **go:** update module k8s.io/utils (ca04ba5 → 229abab) ([#789](https://github.com/home-operations/tuppr/issues/789)) ([889588e](https://github.com/home-operations/tuppr/commit/889588e4eebe82cfaf2d269cc6c5b24e4ab9155b))
* **mise:** update mise tools ([#813](https://github.com/home-operations/tuppr/issues/813)) ([9924add](https://github.com/home-operations/tuppr/commit/9924addb051d67325220dec272fe90740c8cdef6))
* **mise:** update mise tools ([#820](https://github.com/home-operations/tuppr/issues/820)) ([d0136e3](https://github.com/home-operations/tuppr/commit/d0136e35322099ccb236facf00a7b2cd4d307769))
* **mise:** update tool aqua:dadav/helm-schema (0.24.0 → 0.25.0) ([#835](https://github.com/home-operations/tuppr/issues/835)) ([1076f1f](https://github.com/home-operations/tuppr/commit/1076f1ff61b434a9134a2d3e0fedbed197d2204d))
* **mise:** update tool cosign (3.1.6 → 3.1.7) ([#848](https://github.com/home-operations/tuppr/issues/848)) ([8d81e7d](https://github.com/home-operations/tuppr/commit/8d81e7df1874a8f1f7b13d2830b9af4508fa699c))
* **mise:** update tool github:oxc-project/oxc (0.80.0 → 0.81.0) ([#787](https://github.com/home-operations/tuppr/issues/787)) ([35a1f99](https://github.com/home-operations/tuppr/commit/35a1f997f927e7253b7b2eb0192f83fdbf2ab247))
* **mise:** update tool github:oxc-project/oxc (0.81.0 → 0.82.0) ([#810](https://github.com/home-operations/tuppr/issues/810)) ([9aeb3e0](https://github.com/home-operations/tuppr/commit/9aeb3e08f1281653d11fbcbc4286648545f73247))
* **mise:** update tool github:oxc-project/oxc (0.82.0 → 0.83.0) ([#833](https://github.com/home-operations/tuppr/issues/833)) ([ed18ad2](https://github.com/home-operations/tuppr/commit/ed18ad21872cfb4be4749a6fc9ee831c32ddc2bd))
* **mise:** update tool github:oxc-project/oxc (0.83.0 → 0.84.0) ([#863](https://github.com/home-operations/tuppr/issues/863)) ([58fba89](https://github.com/home-operations/tuppr/commit/58fba8935c350e38bdbd326199d1a1d3029aeb45))
* **mise:** update tool go (1.27.4 → 1.27.5) ([#815](https://github.com/home-operations/tuppr/issues/815)) ([96b64fa](https://github.com/home-operations/tuppr/commit/96b64fae1454d71530410a8d4f0d836b96dac134))
* **mise:** update tool helm (4.3.2 → 4.3.3) ([#808](https://github.com/home-operations/tuppr/issues/808)) ([15501ca](https://github.com/home-operations/tuppr/commit/15501cacd8f3b5decab752846d169844d8103e92))
* **mise:** update tool helm-docs (1.14.2 → 1.15.0) ([#790](https://github.com/home-operations/tuppr/issues/790)) ([957ca45](https://github.com/home-operations/tuppr/commit/957ca458ee13e710173918682752b2677f81cb19))
* **mise:** update tool helm-docs (1.15.0 → 1.15.1) ([#791](https://github.com/home-operations/tuppr/issues/791)) ([494f60a](https://github.com/home-operations/tuppr/commit/494f60a8b800ac252d34a573601d80b107df722b))
* **mise:** update tool helm-docs (1.15.1 → 1.16.0) ([#840](https://github.com/home-operations/tuppr/issues/840)) ([56fb578](https://github.com/home-operations/tuppr/commit/56fb578d8d3dc305164a2fe17f8ea7a496f3bb3a))
* **mise:** update tool helm-docs (1.16.0 → 1.16.1) ([#846](https://github.com/home-operations/tuppr/issues/846)) ([e27c7e4](https://github.com/home-operations/tuppr/commit/e27c7e48e5f46600003e1e6abff50709f0d5fe7f))
* **mise:** update tool kubectl (1.37.4 → 1.38.0) ([#841](https://github.com/home-operations/tuppr/issues/841)) ([2a9b892](https://github.com/home-operations/tuppr/commit/2a9b892d69d846b4c51502dfc0a7c4c8b2db0096))
* **mise:** update tool lefthook (2.2.4 → 2.3.0) ([#798](https://github.com/home-operations/tuppr/issues/798)) ([5d22343](https://github.com/home-operations/tuppr/commit/5d22343394786cc42df798856303e0136db092da))
* **mise:** update tool lefthook (2.3.0 → 2.3.1) ([#799](https://github.com/home-operations/tuppr/issues/799)) ([97d308a](https://github.com/home-operations/tuppr/commit/97d308ad56e138dce4751476547ffad030eba1a2))
* **mise:** update tool lefthook (2.3.2 → 2.3.3) ([#832](https://github.com/home-operations/tuppr/issues/832)) ([fff7e27](https://github.com/home-operations/tuppr/commit/fff7e271eb3fddd25e072b298eb05ff68c9894eb))
* **mise:** update tool node (26.13.1 → v26.14.0) ([#785](https://github.com/home-operations/tuppr/issues/785)) ([806c164](https://github.com/home-operations/tuppr/commit/806c164557c4750ea93975f807a8793d58790fbe))
* **mise:** update tool node (26.14.0 → v26.15.0) ([#809](https://github.com/home-operations/tuppr/issues/809)) ([f247be7](https://github.com/home-operations/tuppr/commit/f247be7d8636c7bbd9f75d2500f7b48069841345))
* **mise:** update tool node (26.15.0 → v26.15.1) ([#844](https://github.com/home-operations/tuppr/issues/844)) ([cbce086](https://github.com/home-operations/tuppr/commit/cbce0865337db1cc1addce5bddec5543aa0ee3ac))
* **mise:** update tool pnpm (12.24.0 → 12.25.1) ([#786](https://github.com/home-operations/tuppr/issues/786)) ([0f1d756](https://github.com/home-operations/tuppr/commit/0f1d7567bf8916b11bf9daab2a53b4d1e83e5d0d))
* **mise:** update tool pnpm (12.25.1 → 12.26.0) ([#794](https://github.com/home-operations/tuppr/issues/794)) ([5ec817a](https://github.com/home-operations/tuppr/commit/5ec817a9ed8bb8cedcbfbf970000cc8e69516069))
* **mise:** update tool pnpm (12.26.0 → 12.27.0) ([#802](https://github.com/home-operations/tuppr/issues/802)) ([aac6664](https://github.com/home-operations/tuppr/commit/aac666432f8617bdfe64032500177e218bcfab74))
* **mise:** update tool pnpm (12.29.0 → 12.30.0) ([#845](https://github.com/home-operations/tuppr/issues/845)) ([a4d2967](https://github.com/home-operations/tuppr/commit/a4d2967c131bead91577f16910256b1f46a94d5c))
* **mise:** update tool pnpm (12.30.0 → 12.30.1) ([#847](https://github.com/home-operations/tuppr/issues/847)) ([df2ae04](https://github.com/home-operations/tuppr/commit/df2ae047090a9f05881346672e32b2ed7fcff3c1))
* **mise:** update tool shellcheck (0.11.0 → 0.12.0) ([#795](https://github.com/home-operations/tuppr/issues/795)) ([cd027f3](https://github.com/home-operations/tuppr/commit/cd027f36c8057fc39298f97fd615e7fa784c38d9))
* **mise:** update tool talosctl (1.14.7 → 1.14.8) ([#816](https://github.com/home-operations/tuppr/issues/816)) ([129c056](https://github.com/home-operations/tuppr/commit/129c05689afa3f26c8cbd7ef3e54fdef3c360c3d))
* **mise:** update tool yq (4.54.3 → 4.55.1) ([#824](https://github.com/home-operations/tuppr/issues/824)) ([c7ab96c](https://github.com/home-operations/tuppr/commit/c7ab96cffd570e109cdd2047a5ecab02d257102b))
* **npm:** update dependency @astrojs/starlight (0.43.2 → 0.43.3) ([#817](https://github.com/home-operations/tuppr/issues/817)) ([08b8ea2](https://github.com/home-operations/tuppr/commit/08b8ea221f913520d28c10d54cefafafae5b1dd8))
* **npm:** update dependency @astrojs/starlight (0.43.3 → 0.43.4) ([#855](https://github.com/home-operations/tuppr/issues/855)) ([0455ca8](https://github.com/home-operations/tuppr/commit/0455ca898f7b2b5c719837c818409868331fa61b))
* **npm:** update dependency astro (7.4.13 → 7.4.14) ([#784](https://github.com/home-operations/tuppr/issues/784)) ([8ed0eb8](https://github.com/home-operations/tuppr/commit/8ed0eb83b0801f191937cb5964df9b11ee75d628))
* **npm:** update dependency astro (7.4.14 → 7.5.1) ([#821](https://github.com/home-operations/tuppr/issues/821)) ([bf65d90](https://github.com/home-operations/tuppr/commit/bf65d90a9a71ed39ba1c97b8a6395bc95a258079))
* **npm:** update dependency astro (7.5.1 → 7.5.2) ([#826](https://github.com/home-operations/tuppr/issues/826)) ([ff83242](https://github.com/home-operations/tuppr/commit/ff83242943bd0eabe58d8761846095c5d0f27a03))
* **npm:** update dependency astro (7.5.2 → 7.5.3) ([#856](https://github.com/home-operations/tuppr/issues/856)) ([3157eb4](https://github.com/home-operations/tuppr/commit/3157eb4afd4c8ff6038cf991263e0c6a65faa281))
* **npm:** update dependency astro-mermaid (2.2.1 → 2.2.2) ([#797](https://github.com/home-operations/tuppr/issues/797)) ([4a1ca0e](https://github.com/home-operations/tuppr/commit/4a1ca0e7914771eff3c4256a1045b368483e8825))
* **npm:** update dependency mermaid (12.4.0 → 12.4.1) ([#782](https://github.com/home-operations/tuppr/issues/782)) ([10e9f29](https://github.com/home-operations/tuppr/commit/10e9f293b774f3ef5a47f6967faa21b5dab50d11))
* **npm:** update dependency mermaid to v13 ([#834](https://github.com/home-operations/tuppr/issues/834)) ([5df6e35](https://github.com/home-operations/tuppr/commit/5df6e353e604a337374437a30abfd124486d7742))
* **npm:** update dependency starlight-links-validator (0.27.1 → 0.27.2) ([#811](https://github.com/home-operations/tuppr/issues/811)) ([4520e5d](https://github.com/home-operations/tuppr/commit/4520e5d60323cfe59a30674bbce0f18aeeeac429))

## [0.5.16](https://github.com/home-operations/tuppr/compare/0.5.15...0.5.16) (2026-12-01)


### Bug Fixes

* **coordination:** claim the upgrade turn atomically ([#778](https://github.com/home-operations/tuppr/issues/778)) ([6b456cd](https://github.com/home-operations/tuppr/commit/6b456cd87a01e1885a30daa52b044999f7177d98))


### Miscellaneous Chores

* **github-action:** update action jdx/mise-action (v5.3.0 → v5.4.0) ([#779](https://github.com/home-operations/tuppr/issues/779)) ([9055fcb](https://github.com/home-operations/tuppr/commit/9055fcbcff376f3d8093547f6d0867c482254e89))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.34.0 → v2.35.0) ([#780](https://github.com/home-operations/tuppr/issues/780)) ([04c6c32](https://github.com/home-operations/tuppr/commit/04c6c32f298ebfa143bd59bd62f7b3a12f31a1d1))
* **mise:** update tool pnpm (12.23.0 → 12.24.0) ([#775](https://github.com/home-operations/tuppr/issues/775)) ([1acd68e](https://github.com/home-operations/tuppr/commit/1acd68e968c5d78ae48321065a91e516da183364))

## [0.5.15](https://github.com/home-operations/tuppr/compare/0.5.14...0.5.15) (2026-11-29)


### Features

* **jobs:** allow extra labels on upgrade Job pods ([#772](https://github.com/home-operations/tuppr/issues/772)) ([9c6283d](https://github.com/home-operations/tuppr/commit/9c6283d763a2daa372c6fd346ddb0dd2bd2a9368))


### Bug Fixes

* **talosupgrade:** hold the run silence between batches ([#770](https://github.com/home-operations/tuppr/issues/770)) ([1c1904c](https://github.com/home-operations/tuppr/commit/1c1904c8b0dfa8c334cf66568cb9bce3e36a5ba1))


### Continuous Integration

* **release:** compress image layers with zstd ([82e2156](https://github.com/home-operations/tuppr/commit/82e2156636cd69eaea09987e7839f64ccd9b15c9))


### Miscellaneous Chores

* **container:** update image ghcr.io/siderolabs/kubelet (v1.37.2 → v1.37.3) ([#752](https://github.com/home-operations/tuppr/issues/752)) ([120cd2c](https://github.com/home-operations/tuppr/commit/120cd2c4325325fa6536d7221c737c32ef6f52f4))
* **container:** update talos group (v1.14.6 → v1.14.7) ([#748](https://github.com/home-operations/tuppr/issues/748)) ([6317ff4](https://github.com/home-operations/tuppr/commit/6317ff46d23f3e3e642deddaf63f61528e36c67b))
* **github-action:** update action jdx/mise-action (v5.2.10 → v5.3.0) ([#749](https://github.com/home-operations/tuppr/issues/749)) ([700e8ca](https://github.com/home-operations/tuppr/commit/700e8ca7997f7c060f3ad820d1b068ff00ba34e1))
* **github-action:** update action jdx/mise-action (v5.2.8 → v5.2.9) ([#740](https://github.com/home-operations/tuppr/issues/740)) ([c6d0665](https://github.com/home-operations/tuppr/commit/c6d06650a4ac6b63764cbdd3ce5f44e39b94a5fb))
* **github-action:** update action zizmorcore/zizmor-action (v0.8.1 → v0.9.2) ([#755](https://github.com/home-operations/tuppr/issues/755)) ([2977b8c](https://github.com/home-operations/tuppr/commit/2977b8cfa24f3e4ea1f27573847ad8e6c808e570))
* **github-action:** update github-actions ([#745](https://github.com/home-operations/tuppr/issues/745)) ([e76d3c8](https://github.com/home-operations/tuppr/commit/e76d3c87c7e1ef35c5df5cfdaef567fa9fb3ca63))
* **github-release:** update release helm-unittest/helm-unittest (v1.2.1 → v1.3.0) ([#764](https://github.com/home-operations/tuppr/issues/764)) ([8aa1a23](https://github.com/home-operations/tuppr/commit/8aa1a23423508d21334ff5b783eafa8753c9d13a))
* **go:** update kubernetes monorepo (v0.37.2 → v0.37.3) ([#753](https://github.com/home-operations/tuppr/issues/753)) ([47797ac](https://github.com/home-operations/tuppr/commit/47797ac9d1dde7da763136561708e8b0478c1f05))
* **go:** update module cel.dev/cel-go (v0.33.2 → v0.33.4) ([#737](https://github.com/home-operations/tuppr/issues/737)) ([9778d1f](https://github.com/home-operations/tuppr/commit/9778d1ff355de8724cf543da1402b1889a3af99c))
* **go:** update module github.com/unraid/apprise-go (v0.4.0 → v0.4.1) ([#754](https://github.com/home-operations/tuppr/issues/754)) ([39d1740](https://github.com/home-operations/tuppr/commit/39d17400f4d686bd85266ddf4a4fd48d0f6021c8))
* **mise:** install oxfmt from GitHub releases ([#735](https://github.com/home-operations/tuppr/issues/735)) ([8a70636](https://github.com/home-operations/tuppr/commit/8a7063673bfa336f5f4c7a1444b4741ab5ffea4d))
* **mise:** update mise tools ([#756](https://github.com/home-operations/tuppr/issues/756)) ([1225034](https://github.com/home-operations/tuppr/commit/12250347a0dbad27ab8663ef051158600f954a8f))
* **mise:** update tool cosign (3.1.4 → 3.1.5) ([#763](https://github.com/home-operations/tuppr/issues/763)) ([3680fc3](https://github.com/home-operations/tuppr/commit/3680fc37274d5d41f9802e4c5b18c03406272ae3))
* **mise:** update tool cosign (3.1.5 → 3.1.6) ([#768](https://github.com/home-operations/tuppr/issues/768)) ([1149339](https://github.com/home-operations/tuppr/commit/1149339f270518250692ae2e6e95be7636a55c4e))
* **mise:** update tool github:oxc-project/oxc (0.75.0 → 0.78.0) ([#738](https://github.com/home-operations/tuppr/issues/738)) ([70a3052](https://github.com/home-operations/tuppr/commit/70a3052d88b7a4fa8cd0287255e3cd6776641de8))
* **mise:** update tool github:oxc-project/oxc (0.78.0 → 0.79.0) ([#743](https://github.com/home-operations/tuppr/issues/743)) ([a7be83b](https://github.com/home-operations/tuppr/commit/a7be83badf82fc70f65999971c1aa004865b1b4f))
* **mise:** update tool github:oxc-project/oxc (0.79.0 → 0.80.0) ([#758](https://github.com/home-operations/tuppr/issues/758)) ([41d9819](https://github.com/home-operations/tuppr/commit/41d98192b82140b8d11694093850a0ae27c1bf6c))
* **mise:** update tool go:golang.org/x/vuln/cmd/govulncheck (1.9.0 → v1.10.0) ([#739](https://github.com/home-operations/tuppr/issues/739)) ([217a919](https://github.com/home-operations/tuppr/commit/217a91945d2ce1bd0b3eef7e248c5d1643a47c94))
* **mise:** update tool kubectl (1.37.2 → 1.37.3) ([#767](https://github.com/home-operations/tuppr/issues/767)) ([f77f956](https://github.com/home-operations/tuppr/commit/f77f95696be6dc45d1870a86f428024e83740734))
* **mise:** update tool lefthook (2.2.2 → 2.2.3) ([#759](https://github.com/home-operations/tuppr/issues/759)) ([24fde23](https://github.com/home-operations/tuppr/commit/24fde23dc8199e835ac9906f0dca8ce72eb64ad1))
* **mise:** update tool lefthook (2.2.3 → 2.2.4) ([#771](https://github.com/home-operations/tuppr/issues/771)) ([3f9f40e](https://github.com/home-operations/tuppr/commit/3f9f40e74efcbcd3738fbd94d0f6a02ae88c51d0))
* **mise:** update tool pnpm (12.21.0 → 12.22.0) ([#747](https://github.com/home-operations/tuppr/issues/747)) ([d93db3c](https://github.com/home-operations/tuppr/commit/d93db3c748c2fc9fab865ceadc490c790faa7aa6))
* **mise:** update tool setup-envtest (0.25.2 → 0.25.3) ([#741](https://github.com/home-operations/tuppr/issues/741)) ([8a3688e](https://github.com/home-operations/tuppr/commit/8a3688edda7ac3fd6849188c591d04c6fd47f577))
* **mise:** update tool talosctl (1.14.6 → 1.14.7) ([#760](https://github.com/home-operations/tuppr/issues/760)) ([5b7ef74](https://github.com/home-operations/tuppr/commit/5b7ef74fd4437bd67ae12e747ea1d4be8476f835))
* **mise:** update tool zizmor (1.33.0 → 1.33.1) ([#757](https://github.com/home-operations/tuppr/issues/757)) ([7d47210](https://github.com/home-operations/tuppr/commit/7d47210529824b706b0af8b5a689d3e24f8d701b))
* **npm:** update dependency @astrojs/starlight (0.43.1 → 0.43.2) ([#761](https://github.com/home-operations/tuppr/issues/761)) ([204e800](https://github.com/home-operations/tuppr/commit/204e800d4c783884511ebc07829102e971b70430))
* **npm:** update dependency astro (7.4.12 → 7.4.13) ([#742](https://github.com/home-operations/tuppr/issues/742)) ([8166c53](https://github.com/home-operations/tuppr/commit/8166c53d3acc2a71b16d6a172025d0c5b57bc9a4))
* **npm:** update dependency astro-mermaid (2.2.0 → 2.2.1) ([#765](https://github.com/home-operations/tuppr/issues/765)) ([bc1fa4e](https://github.com/home-operations/tuppr/commit/bc1fa4e5b2dadff97f8d19b959c4f22d70fa8410))
* **npm:** update dependency mermaid (12.3.0 → 12.4.0) ([#766](https://github.com/home-operations/tuppr/issues/766)) ([357cc3f](https://github.com/home-operations/tuppr/commit/357cc3fb12d67d1f1a713fd9a97a7af5db5b6f34))
* **npm:** update dependency starlight-links-validator (0.27.0 → 0.27.1) ([#762](https://github.com/home-operations/tuppr/issues/762)) ([56aa0d0](https://github.com/home-operations/tuppr/commit/56aa0d0eec2e652e203b8f18a300124d24b223f9))

## [0.5.14](https://github.com/home-operations/tuppr/compare/0.5.13...0.5.14) (2026-11-16)


### Bug Fixes

* **talosupgrade:** wait out verification errors for a rebooting node whose Job is gone ([#671](https://github.com/home-operations/tuppr/issues/671)) ([ab2f055](https://github.com/home-operations/tuppr/commit/ab2f055080ccc0523b68b51cbd89e5dd0b3c420a))


### Build System

* **deps:** migrate from gopkg.in/yaml.v3 to go.yaml.in/yaml/v4 ([#718](https://github.com/home-operations/tuppr/issues/718)) ([60d1402](https://github.com/home-operations/tuppr/commit/60d1402cb3daee4bd6801127fbf4a746b70140d0))


### Miscellaneous Chores

* **container:** update talos group (v1.14.5 → v1.14.6) ([#720](https://github.com/home-operations/tuppr/issues/720)) ([9dd0915](https://github.com/home-operations/tuppr/commit/9dd09157af4de16f1f16dd9809023ad40e2034bf))
* **github-action:** update action docker/github-builder (v1.18.1 → v1.19.0) ([#713](https://github.com/home-operations/tuppr/issues/713)) ([3989d0c](https://github.com/home-operations/tuppr/commit/3989d0cd61dcf7424ebc89a227df96dd36ee3870))
* **github-action:** update action docker/login-action (v4.7.0 → v4.8.0) ([#712](https://github.com/home-operations/tuppr/issues/712)) ([e706402](https://github.com/home-operations/tuppr/commit/e7064020b0adf7ce90065814f1920910ff9d3718))
* **github-action:** update action jdx/mise-action (v5.2.6 → v5.2.7) ([#715](https://github.com/home-operations/tuppr/issues/715)) ([92dec5f](https://github.com/home-operations/tuppr/commit/92dec5f54e493e4cb60cb5dee7d86bb55148a6e7))
* **github-action:** update action jdx/mise-action (v5.2.7 → v5.2.8) ([#731](https://github.com/home-operations/tuppr/issues/731)) ([4977b41](https://github.com/home-operations/tuppr/commit/4977b41e60cd9d5ea4d7bc135514679af969ae97))
* **go:** update module github.com/cosi-project/runtime (v1.17.0 → v1.17.1) ([#716](https://github.com/home-operations/tuppr/issues/716)) ([b00810d](https://github.com/home-operations/tuppr/commit/b00810d888ca99df7a83560a97c8fa20c5db2f0c))
* **go:** update module golang.org/x/sync (v0.24.0 → v0.25.0) ([#717](https://github.com/home-operations/tuppr/issues/717)) ([7515f2c](https://github.com/home-operations/tuppr/commit/7515f2cd31e272ed15d57a18a9368a7a1a6bbaf0))
* **go:** update module sigs.k8s.io/controller-runtime (v0.25.2 → v0.25.3) ([#732](https://github.com/home-operations/tuppr/issues/732)) ([0cb976a](https://github.com/home-operations/tuppr/commit/0cb976a01121df5390b261c4c02731587604567a))
* **mise:** update tool go (1.27.3 → 1.27.4) ([#725](https://github.com/home-operations/tuppr/issues/725)) ([82a325e](https://github.com/home-operations/tuppr/commit/82a325ec7cb02e8af781e2c05acd291e50fd853f))
* **mise:** update tool helm (4.3.1 → 4.3.2) ([#733](https://github.com/home-operations/tuppr/issues/733)) ([68de230](https://github.com/home-operations/tuppr/commit/68de230d9484c03e37ba25456f68af3fedfdd886))
* **mise:** update tool node (26.13.0 → v26.13.1) ([#723](https://github.com/home-operations/tuppr/issues/723)) ([badbeca](https://github.com/home-operations/tuppr/commit/badbecaebd195cb8c3acaa341d809ca8a93e931d))
* **mise:** update tool pnpm (12.17.0 → 12.18.0) ([#710](https://github.com/home-operations/tuppr/issues/710)) ([e9f048f](https://github.com/home-operations/tuppr/commit/e9f048f740b9c66bb68cf6aa6232befdca724f4d))
* **mise:** update tool pnpm (12.18.0 → 12.20.0) ([#730](https://github.com/home-operations/tuppr/issues/730)) ([1e6d4fa](https://github.com/home-operations/tuppr/commit/1e6d4faf65e2d9384e7cab8993c6e785ea9cb3ca))
* **mise:** update tool pnpm (12.20.0 → 12.21.0) ([#734](https://github.com/home-operations/tuppr/issues/734)) ([ec761d1](https://github.com/home-operations/tuppr/commit/ec761d1cf150c96de640c58a82aef4e14eb33d9b))
* **mise:** update tool talosctl (1.14.5 → 1.14.6) ([#727](https://github.com/home-operations/tuppr/issues/727)) ([b1ad208](https://github.com/home-operations/tuppr/commit/b1ad208e92c6005365f8be91a2af365598d53c76))
* **mise:** update tool yq (4.54.1 → 4.54.2) ([#714](https://github.com/home-operations/tuppr/issues/714)) ([4f99849](https://github.com/home-operations/tuppr/commit/4f9984907689b6111f22d97304a680e041c95a78))
* **mise:** update tool yq (4.54.2 → 4.54.3) ([#722](https://github.com/home-operations/tuppr/issues/722)) ([440e2ec](https://github.com/home-operations/tuppr/commit/440e2ec90554e1773d07e0d1d080879eebc2b104))
* **npm:** update dependency @astrojs/starlight (0.42.10 → 0.42.11) ([#726](https://github.com/home-operations/tuppr/issues/726)) ([953c07f](https://github.com/home-operations/tuppr/commit/953c07f588df9564297fc26dbe59858f85d0965c))
* **npm:** update dependency @astrojs/starlight (0.42.11 → 0.43.1) ([#729](https://github.com/home-operations/tuppr/issues/729)) ([410fcb1](https://github.com/home-operations/tuppr/commit/410fcb19b3c398f257af9c2dbeb7864d0986b1bf))
* **npm:** update dependency astro (7.4.10 → 7.4.11) ([#724](https://github.com/home-operations/tuppr/issues/724)) ([217c9ea](https://github.com/home-operations/tuppr/commit/217c9eadd649a57d13bfaf816d749ed8426a7de9))
* **npm:** update dependency astro (7.4.11 → 7.4.12) ([#728](https://github.com/home-operations/tuppr/issues/728)) ([928419a](https://github.com/home-operations/tuppr/commit/928419aa65d1fe1af034a6eb99fc172f2f849cae))
* **npm:** update dependency astro (7.4.7 → 7.4.8) ([#719](https://github.com/home-operations/tuppr/issues/719)) ([54387fe](https://github.com/home-operations/tuppr/commit/54387fed1ec70a33c3294d2116cdb4b9108b8518))
* **npm:** update dependency astro (7.4.8 → 7.4.10) ([#721](https://github.com/home-operations/tuppr/issues/721)) ([1bcf257](https://github.com/home-operations/tuppr/commit/1bcf2578e15d1973574b7345393ffbc1f5a98881))

## [0.5.13](https://github.com/home-operations/tuppr/compare/0.5.12...0.5.13) (2026-11-07)


### Bug Fixes

* **drain:** retry evictions a PodDisruptionBudget refuses ([#703](https://github.com/home-operations/tuppr/issues/703)) ([fcefa81](https://github.com/home-operations/tuppr/commit/fcefa8129ce13932a44bbe252ff5a201bb6bfef0))
* **healthcheck:** evaluate health checks once per reconcile instead of blocking ([#683](https://github.com/home-operations/tuppr/issues/683)) ([a051c1b](https://github.com/home-operations/tuppr/commit/a051c1bcd84045ced7ec57e5c88d3522ea6bb034))
* **talosupgrade:** upgrade one control-plane node at a time ([#669](https://github.com/home-operations/tuppr/issues/669)) ([7f1bd46](https://github.com/home-operations/tuppr/commit/7f1bd467f1d558535838277136f3e164bdf07917))


### Miscellaneous Chores

* **github-action:** update github-actions ([#704](https://github.com/home-operations/tuppr/issues/704)) ([2f8bd7f](https://github.com/home-operations/tuppr/commit/2f8bd7f3c17637b41cdc0d71a052fa3e19d055ab))
* **go:** update module github.com/cosi-project/runtime (v1.16.4 → v1.17.0) ([#700](https://github.com/home-operations/tuppr/issues/700)) ([eb2bf37](https://github.com/home-operations/tuppr/commit/eb2bf375338bc5199429def224e91d2e11d8fc71))
* **mise:** update mise tools ([#706](https://github.com/home-operations/tuppr/issues/706)) ([ab30b8a](https://github.com/home-operations/tuppr/commit/ab30b8ae83de10ad89909e64275f63f06db7d661))
* **npm:** update dependency @astrojs/starlight (0.42.8 → 0.42.9) ([#705](https://github.com/home-operations/tuppr/issues/705)) ([6d5f55d](https://github.com/home-operations/tuppr/commit/6d5f55d50f523a6f9626e34dbda43bf7d0ab171b))
* **npm:** update dependency @astrojs/starlight (0.42.9 → 0.42.10) ([#709](https://github.com/home-operations/tuppr/issues/709)) ([6e7143f](https://github.com/home-operations/tuppr/commit/6e7143fa01986ea9fa40a8c77d3db1f44d5d5cb1))
* **npm:** update dependency astro (7.4.5 → 7.4.6) ([#707](https://github.com/home-operations/tuppr/issues/707)) ([3957c07](https://github.com/home-operations/tuppr/commit/3957c07af5d13f3d42d8c3a28e31e0c4e9225fbf))
* **npm:** update dependency astro (7.4.6 → 7.4.7) ([#708](https://github.com/home-operations/tuppr/issues/708)) ([e42152c](https://github.com/home-operations/tuppr/commit/e42152cb390dff1a54c226112c7a25d931d0d6d9))
* **npm:** update dependency mermaid (12.2.0 → 12.3.0) ([#701](https://github.com/home-operations/tuppr/issues/701)) ([c3e1009](https://github.com/home-operations/tuppr/commit/c3e1009da9f518ff58e79bca04cb35336792c600))

## [0.5.12](https://github.com/home-operations/tuppr/compare/0.5.11...0.5.12) (2026-11-03)


### Features

* **rbac:** scope Secret and Job access to the controller namespace ([#698](https://github.com/home-operations/tuppr/issues/698)) ([5f6f6bb](https://github.com/home-operations/tuppr/commit/5f6f6bbeb8e4cc5651f83eefd79bb04b39a72469))
* **talosupgrade:** wait for cluster health before each batch ([#668](https://github.com/home-operations/tuppr/issues/668)) ([a6c02c9](https://github.com/home-operations/tuppr/commit/a6c02c99e48dcc501046986ae4762ba985739cd1))
* **webhook:** validate the Talos upgrade path and Kubernetes support per node ([#672](https://github.com/home-operations/tuppr/issues/672)) ([ad3efcb](https://github.com/home-operations/tuppr/commit/ad3efcbea5a8ab7bd7173c7c9858ec27f6f907a3))


### Continuous Integration

* **govulncheck:** run the scan on a schedule ([9352e38](https://github.com/home-operations/tuppr/commit/9352e3822b4498f59ce999fe2b7937a6a1db6265))
* replace the shared workflow-lint action with zizmor-action ([2147d80](https://github.com/home-operations/tuppr/commit/2147d805c862a18124970dfdf817db295a7714c5))


### Miscellaneous Chores

* **go:** update module github.com/netresearch/go-cron (v0.18.0 → v0.19.0) ([#693](https://github.com/home-operations/tuppr/issues/693)) ([60df908](https://github.com/home-operations/tuppr/commit/60df908763c3faddb1c010a3342cc4aa1c39a276))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.33.1 → v2.34.0) ([#694](https://github.com/home-operations/tuppr/issues/694)) ([abda6b5](https://github.com/home-operations/tuppr/commit/abda6b54684c4fcff56b646b842df297056a7686))
* **go:** update module github.com/siderolabs/talos/pkg/machinery (v1.14.4 → v1.14.5) ([#697](https://github.com/home-operations/tuppr/issues/697)) ([e2255cc](https://github.com/home-operations/tuppr/commit/e2255cc3b669abd544c5378cc420dccf43f9b53d))
* **npm:** update dependency astro (7.4.4 → 7.4.5) ([#695](https://github.com/home-operations/tuppr/issues/695)) ([90752cb](https://github.com/home-operations/tuppr/commit/90752cb5a1fc38a6fcd6c1541f34148561a2d5de))
* **renovate:** stop stranding lone Talos updates and match talosctl ([#696](https://github.com/home-operations/tuppr/issues/696)) ([459506b](https://github.com/home-operations/tuppr/commit/459506b449e106ba271702fd10866905bfded626))

## [0.5.11](https://github.com/home-operations/tuppr/compare/0.5.10...0.5.11) (2026-10-31)


### Bug Fixes

* **container:** update talos group ([#662](https://github.com/home-operations/tuppr/issues/662)) ([09e2997](https://github.com/home-operations/tuppr/commit/09e2997268e61daa31912ffb9e45e6252cff1f29))
* **go:** update module k8s.io/utils (cf1189d → ca04ba5) ([#661](https://github.com/home-operations/tuppr/issues/661)) ([c3a4525](https://github.com/home-operations/tuppr/commit/c3a4525f362715faae1d6657f580e12a75def213))


### Documentation

* build the docs site with Astro Starlight instead of MkDocs ([#665](https://github.com/home-operations/tuppr/issues/665)) ([4ea10a9](https://github.com/home-operations/tuppr/commit/4ea10a956ba4b57b57dcee8a6e948bcfb372ecca))


### Continuous Integration

* mark issues and PRs stale after 180 days, close 14 days later ([fe91749](https://github.com/home-operations/tuppr/commit/fe91749c6db40649a5e3773a3dae40011571fc64))


### Miscellaneous Chores

* **container:** update image ghcr.io/siderolabs/kubelet (v1.37.1 → v1.37.2) ([#667](https://github.com/home-operations/tuppr/issues/667)) ([735d843](https://github.com/home-operations/tuppr/commit/735d843d3a89ee25a527fa0432621826a8ac0c8f))
* **github-action:** update action docker/github-builder (v1.18.0 → v1.18.1) ([#658](https://github.com/home-operations/tuppr/issues/658)) ([b400fa3](https://github.com/home-operations/tuppr/commit/b400fa3a99ff953306fdd173486fc25ef9f1f3f3))
* **github-action:** update action docker/login-action (v4.6.0 → v4.7.0) ([#663](https://github.com/home-operations/tuppr/issues/663)) ([f046359](https://github.com/home-operations/tuppr/commit/f0463594a62fbec27607b7dda2421100ef455486))
* **github-action:** update action jdx/mise-action (v5.2.1 → v5.2.2) ([#657](https://github.com/home-operations/tuppr/issues/657)) ([422f696](https://github.com/home-operations/tuppr/commit/422f696cf7421f6bf8296485d4a5a327a8dbd1de))
* **github-action:** update action jdx/mise-action (v5.2.2 → v5.2.3) ([#664](https://github.com/home-operations/tuppr/issues/664)) ([895a0bb](https://github.com/home-operations/tuppr/commit/895a0bb70456516e53f986620f4c2b567389a476))
* **github-action:** update action jdx/mise-action (v5.2.2 → v5.2.3) ([#666](https://github.com/home-operations/tuppr/issues/666)) ([787b9fd](https://github.com/home-operations/tuppr/commit/787b9fd63259ab5f1112de64ec4243206f53a53b))
* **github-action:** update action jdx/mise-action (v5.2.3 → v5.2.4) ([#677](https://github.com/home-operations/tuppr/issues/677)) ([801ae6e](https://github.com/home-operations/tuppr/commit/801ae6e04f163bacbedb52d12bce477409b45353))
* **github-action:** update action jdx/mise-action (v5.2.4 → v5.2.5) ([#686](https://github.com/home-operations/tuppr/issues/686)) ([5abfeb7](https://github.com/home-operations/tuppr/commit/5abfeb70c1a4f3392e7a5654e5cc80dac2800935))
* **github-action:** update github-actions ([#650](https://github.com/home-operations/tuppr/issues/650)) ([d7bf85d](https://github.com/home-operations/tuppr/commit/d7bf85d96099f48d87f5f432765aa4a40272319f))
* **go:** update kubernetes monorepo (v0.37.1 → v0.37.2) ([#684](https://github.com/home-operations/tuppr/issues/684)) ([07aa104](https://github.com/home-operations/tuppr/commit/07aa104f5cae7eef30e0e340711de7099f010522))
* **go:** update module cel.dev/cel-go (v0.32.0 → v0.33.1) ([#675](https://github.com/home-operations/tuppr/issues/675)) ([90008a3](https://github.com/home-operations/tuppr/commit/90008a39922105bf8f7abe38c0c9f6173439067d))
* **go:** update module cel.dev/cel-go (v0.33.1 → v0.33.2) ([#687](https://github.com/home-operations/tuppr/issues/687)) ([35f8578](https://github.com/home-operations/tuppr/commit/35f857866c22b4e9be141efbcd04df51ec9a440a))
* **go:** update module github.com/cosi-project/runtime (v1.16.3 → v1.16.4) ([#685](https://github.com/home-operations/tuppr/issues/685)) ([7ad5dc2](https://github.com/home-operations/tuppr/commit/7ad5dc290978b6f8c4fffbefae78ea906251b775))
* **go:** update module github.com/netresearch/go-cron (v0.16.1 → v0.17.0) ([#670](https://github.com/home-operations/tuppr/issues/670)) ([b7796c2](https://github.com/home-operations/tuppr/commit/b7796c238f4f508b169ce726ad08565f2ffc5310))
* **go:** update module github.com/netresearch/go-cron (v0.17.0 → v0.18.0) ([#690](https://github.com/home-operations/tuppr/issues/690)) ([ab93314](https://github.com/home-operations/tuppr/commit/ab93314512fb1cc12a5b5a8ba3704a0fbb27235d))
* **go:** update module github.com/unraid/apprise-go (v0.3.3 → v0.4.0) ([#676](https://github.com/home-operations/tuppr/issues/676)) ([92e1bd0](https://github.com/home-operations/tuppr/commit/92e1bd09f51eed008f467bf8246c8d4f9e204564))
* **go:** update module google.golang.org/grpc (v1.84.0 → v1.85.0) ([#678](https://github.com/home-operations/tuppr/issues/678)) ([389227e](https://github.com/home-operations/tuppr/commit/389227ecce5d4845a9729d912b986d27feba9a87))
* **mise:** update mise tools ([#673](https://github.com/home-operations/tuppr/issues/673)) ([6140b46](https://github.com/home-operations/tuppr/commit/6140b466fb06a7b81e0eb2e256b2b86893c9560d))
* **mise:** update tool aqua:astral-sh/uv (0.13.1 → 0.13.2) ([#653](https://github.com/home-operations/tuppr/issues/653)) ([d228225](https://github.com/home-operations/tuppr/commit/d2282250477984afd426893e0ffb669afb76a67a))
* **mise:** update tool aqua:astral-sh/uv (0.13.2 → 0.13.3) ([#654](https://github.com/home-operations/tuppr/issues/654)) ([0dacee2](https://github.com/home-operations/tuppr/commit/0dacee240ce22cfe110ad5d35fd35290e9141599))
* **mise:** update tool aqua:astral-sh/uv (0.13.3 → 0.13.4) ([#655](https://github.com/home-operations/tuppr/issues/655)) ([01c266a](https://github.com/home-operations/tuppr/commit/01c266afbc4b19e9f89abd88255041a00ab937df))
* **mise:** update tool aqua:astral-sh/uv (0.13.4 → 0.13.5) ([#659](https://github.com/home-operations/tuppr/issues/659)) ([a9a9da9](https://github.com/home-operations/tuppr/commit/a9a9da9ec2ca0f103aa1a148f6178aa3a2b707f3))
* **mise:** update tool cosign (3.1.3 → 3.1.4) ([#656](https://github.com/home-operations/tuppr/issues/656)) ([39823e0](https://github.com/home-operations/tuppr/commit/39823e09e945099c95a70366c95fe37626b2ba50))
* **mise:** update tool node (26.12.1 → v26.13.0) ([#680](https://github.com/home-operations/tuppr/issues/680)) ([3ca45e5](https://github.com/home-operations/tuppr/commit/3ca45e53c1b26cff01c4225f4e70cbb37f5e9235))
* **mise:** update tool oxfmt (0.73.0 → 0.74.0) ([#651](https://github.com/home-operations/tuppr/issues/651)) ([dc30bcd](https://github.com/home-operations/tuppr/commit/dc30bcdf99cfb8f3ed3a2c4796832db3db1dabc4))
* **mise:** update tool oxfmt (0.74.0 → 0.75.0) ([#679](https://github.com/home-operations/tuppr/issues/679)) ([d7d9271](https://github.com/home-operations/tuppr/commit/d7d9271e8f74a179a127e032b6205085c665fe49))
* **mise:** update tool stern (1.34.0 → 1.35.0) ([#660](https://github.com/home-operations/tuppr/issues/660)) ([1cd3bd0](https://github.com/home-operations/tuppr/commit/1cd3bd082638701c5c9be51c79a074852de57508))
* **npm:** update dependency @astrojs/starlight (0.42.7 → 0.42.8) ([#688](https://github.com/home-operations/tuppr/issues/688)) ([02b6901](https://github.com/home-operations/tuppr/commit/02b69018391e861180012c219e51c97cc4430730))
* **npm:** update dependency astro (7.4.2 → 7.4.4) ([#689](https://github.com/home-operations/tuppr/issues/689)) ([c1a0286](https://github.com/home-operations/tuppr/commit/c1a02863f9f7ac1271de3f187bd115624420bde2))
* **renovate:** extend the org preset from home-operations/.github ([512d955](https://github.com/home-operations/tuppr/commit/512d9551e27862c704b053857e70e085aa6c5eef))

## [0.5.10](https://github.com/home-operations/tuppr/compare/0.5.9...0.5.10) (2026-10-21)


### Features

* **go:** update module github.com/prometheus/client_golang (v1.24.1 → v1.25.0) ([#647](https://github.com/home-operations/tuppr/issues/647)) ([ebb7408](https://github.com/home-operations/tuppr/commit/ebb74087d5f3c67ddef36d0a32e8822eb1d4daca))


### Miscellaneous Chores

* **github-action:** update action jdx/mise-action (v5.1.2 → v5.2.0) ([#645](https://github.com/home-operations/tuppr/issues/645)) ([cace062](https://github.com/home-operations/tuppr/commit/cace062c8e00d585f6f11247b9c860d688c28440))
* **mise:** update mise tools ([#642](https://github.com/home-operations/tuppr/issues/642)) ([4508685](https://github.com/home-operations/tuppr/commit/4508685fbc6772598e55516d72386798cdff9a32))
* **mise:** update mise tools ([#646](https://github.com/home-operations/tuppr/issues/646)) ([f7f13e4](https://github.com/home-operations/tuppr/commit/f7f13e40ccd419ca2b55eb7a1ab2dfe99838b104))
* **mise:** update tool aqua:dadav/helm-schema (0.23.5 → 0.24.0) ([#649](https://github.com/home-operations/tuppr/issues/649)) ([a181ce2](https://github.com/home-operations/tuppr/commit/a181ce2ae9b49a88fb79e1c9056f0c09515e872f))
* **mise:** update tool go (1.27.2 → 1.27.3) ([#648](https://github.com/home-operations/tuppr/issues/648)) ([2cae3b2](https://github.com/home-operations/tuppr/commit/2cae3b24d47356b2da68663c61e65ae399fb40d7))
* **mise:** update tool kube-controller-tools (0.22.0 → v0.23.0) ([#643](https://github.com/home-operations/tuppr/issues/643)) ([6594d6f](https://github.com/home-operations/tuppr/commit/6594d6ff8f203a13e4a460b20a05768faf864e7a))

## [0.5.9](https://github.com/home-operations/tuppr/compare/0.5.8...0.5.9) (2026-10-18)


### Bug Fixes

* **container:** update talos group ([#634](https://github.com/home-operations/tuppr/issues/634)) ([8dd95dc](https://github.com/home-operations/tuppr/commit/8dd95dcc738f8ef029cc76da00d69fdf326e5022))
* **drain:** retry node uncordon conflicts ([#637](https://github.com/home-operations/tuppr/issues/637)) ([d5f6aaa](https://github.com/home-operations/tuppr/commit/d5f6aaa63feebfe75a64a23ac415efa71b17317b))


### Miscellaneous Chores

* **github-action:** update github-actions ([#640](https://github.com/home-operations/tuppr/issues/640)) ([743ad0c](https://github.com/home-operations/tuppr/commit/743ad0cf5f5d69731ab777bad64efacf8a933311))
* **mise:** update mise tools ([#641](https://github.com/home-operations/tuppr/issues/641)) ([6bc7521](https://github.com/home-operations/tuppr/commit/6bc7521b1d6f7c515bae7f7c5692682114f20146))
* **mise:** update tool lefthook (2.2.1 → 2.2.2) ([#638](https://github.com/home-operations/tuppr/issues/638)) ([6ac039f](https://github.com/home-operations/tuppr/commit/6ac039f946674fe075b1e701732817bc625489d0))

## [0.5.8](https://github.com/home-operations/tuppr/compare/0.5.7...0.5.8) (2026-10-14)


### Features

* **go:** update module github.com/onsi/gomega (v1.43.1 → v1.44.0) ([#605](https://github.com/home-operations/tuppr/issues/605)) ([d8b4bf9](https://github.com/home-operations/tuppr/commit/d8b4bf917bcdedb066031c18aeb84856e45a72fb))
* **talosupgrade:** per-check skipAfterPreHooks instead of suppressing all health checks after pre-hooks ([#633](https://github.com/home-operations/tuppr/issues/633)) ([791197d](https://github.com/home-operations/tuppr/commit/791197de6a8e6206f307f5e2f27ae906cf150c05))


### Bug Fixes

* **container:** update image ghcr.io/siderolabs/kubelet (v1.37.0 → v1.37.1) ([#602](https://github.com/home-operations/tuppr/issues/602)) ([25196da](https://github.com/home-operations/tuppr/commit/25196da141b623acec7a422005e57a7c9312d174))
* **container:** update image ghcr.io/siderolabs/talos (v1.14.1 → v1.14.2) ([#610](https://github.com/home-operations/tuppr/issues/610)) ([bd0f18d](https://github.com/home-operations/tuppr/commit/bd0f18de151c6d11bb239bf2f95015f11c65d017))
* **go:** update kubernetes monorepo (v0.37.0 → v0.37.1) ([#601](https://github.com/home-operations/tuppr/issues/601)) ([71a0d9b](https://github.com/home-operations/tuppr/commit/71a0d9b7648809fc77b08c6da3cb92ded5765c21))
* **go:** update module github.com/netresearch/go-cron (v0.16.0 → v0.16.1) ([#599](https://github.com/home-operations/tuppr/issues/599)) ([85fd7e6](https://github.com/home-operations/tuppr/commit/85fd7e650477f73af89b189ad7d25c6987eefd26))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.33.0 → v2.33.1) ([#632](https://github.com/home-operations/tuppr/issues/632)) ([3d69266](https://github.com/home-operations/tuppr/commit/3d6926649d984b411cf1fa90a3dd2de2f40af2ab))
* **go:** update module sigs.k8s.io/controller-runtime (v0.25.1 → v0.25.2) ([#631](https://github.com/home-operations/tuppr/issues/631)) ([ef9d223](https://github.com/home-operations/tuppr/commit/ef9d223026c902837cd79da98ca9b3881b5ba7e6))


### Documentation

* **agents:** point to the org AI Usage Policy instead of restating it ([5c3988e](https://github.com/home-operations/tuppr/commit/5c3988e3f864429a0b7501726739ada167fb06c9))
* **agents:** update AI usage policy summary ([e4ecd11](https://github.com/home-operations/tuppr/commit/e4ecd1171153b302bdc84066f7ac9434f9ae3b22))


### Tests

* **integration:** wait for upgrade CRs to be gone before the next spec ([#600](https://github.com/home-operations/tuppr/issues/600)) ([96258e1](https://github.com/home-operations/tuppr/commit/96258e16e4c97120449ff5b298478908367dbe00))


### Continuous Integration

* **renovate:** regenerate generated files on Renovate pull requests ([#629](https://github.com/home-operations/tuppr/issues/629)) ([f8d43ed](https://github.com/home-operations/tuppr/commit/f8d43edbed289a733e151d88e833935137710973))
* **renovate:** remove the dispatch workflow ([6c65338](https://github.com/home-operations/tuppr/commit/6c6533853a52bba4762ba969a97fefcc501e8b57))


### Miscellaneous Chores

* **deps:** bump Go to 1.27.2 and golang.org/x/net to v0.60.0 ([#626](https://github.com/home-operations/tuppr/issues/626)) ([377fbf0](https://github.com/home-operations/tuppr/commit/377fbf03df05420ca833230233e67877e5f343d4))
* **github-action:** update action jdx/mise-action (v4.3.0 → v5.0.0) ([#614](https://github.com/home-operations/tuppr/issues/614)) ([90af398](https://github.com/home-operations/tuppr/commit/90af398b5cdda0f90f2785d5be6955641b0a1075))
* **github-action:** update action jdx/mise-action (v5.0.0 → v5.0.1) ([#619](https://github.com/home-operations/tuppr/issues/619)) ([7ff691e](https://github.com/home-operations/tuppr/commit/7ff691ef7ab5f15a460228f2a161271554da4fe6))
* **github-action:** update action jdx/mise-action (v5.0.1 → v5.1.1) ([#622](https://github.com/home-operations/tuppr/issues/622)) ([6f57a1d](https://github.com/home-operations/tuppr/commit/6f57a1db534e33c860b7f64bc70bc51e9c48121c))
* **github-action:** update github-actions ([#627](https://github.com/home-operations/tuppr/issues/627)) ([a1e350c](https://github.com/home-operations/tuppr/commit/a1e350c22c771fd459933e865e293d4f7a5193aa))
* **github-release:** update release helm-unittest/helm-unittest (v1.1.2 → v1.2.0) ([#613](https://github.com/home-operations/tuppr/issues/613)) ([35d83b7](https://github.com/home-operations/tuppr/commit/35d83b70afbf3b141087ae2ec6caf9763308eb6f))
* **github-release:** update release helm-unittest/helm-unittest (v1.2.0 → v1.2.1) ([#618](https://github.com/home-operations/tuppr/issues/618)) ([e4f7de6](https://github.com/home-operations/tuppr/commit/e4f7de6646c12c4b5b65cabff7ef376b829d73a1))
* **mise:** update mise tools ([#617](https://github.com/home-operations/tuppr/issues/617)) ([8344825](https://github.com/home-operations/tuppr/commit/8344825074a0124be70c58734415f632f9e848e0))
* **mise:** update mise tools ([#625](https://github.com/home-operations/tuppr/issues/625)) ([60f4e34](https://github.com/home-operations/tuppr/commit/60f4e34f8f2175c57cf1da7233698310ca1e8fb4))
* **mise:** update mise tools ([#628](https://github.com/home-operations/tuppr/issues/628)) ([e656baa](https://github.com/home-operations/tuppr/commit/e656baaee4683e76e8f24c6d1503a1b77934ddfd))
* **mise:** update tool aqua:astral-sh/uv (0.12.15 → 0.12.16) ([#596](https://github.com/home-operations/tuppr/issues/596)) ([e48e64b](https://github.com/home-operations/tuppr/commit/e48e64b3da106a1691f1389f48092b8664466a23))
* **mise:** update tool aqua:astral-sh/uv (0.12.16 → 0.12.17) ([#598](https://github.com/home-operations/tuppr/issues/598)) ([9098bfd](https://github.com/home-operations/tuppr/commit/9098bfd239afafd0994c5bc9c1502b9407af17bb))
* **mise:** update tool aqua:astral-sh/uv (0.12.17 → 0.12.18) ([#606](https://github.com/home-operations/tuppr/issues/606)) ([cfda587](https://github.com/home-operations/tuppr/commit/cfda5877a81280ce838551a527b546744ed0da54))
* **mise:** update tool aqua:astral-sh/uv (0.12.18 → 0.12.19) ([#609](https://github.com/home-operations/tuppr/issues/609)) ([f90fba1](https://github.com/home-operations/tuppr/commit/f90fba1840dfb57df89e1193a5e2adfac506c9df))
* **mise:** update tool aqua:astral-sh/uv (0.12.19 → 0.12.20) ([#612](https://github.com/home-operations/tuppr/issues/612)) ([5a2ced7](https://github.com/home-operations/tuppr/commit/5a2ced7668c8bb2025e28dffce5f1d3686d64dfc))
* **mise:** update tool golangci-lint (2.13.2 → 2.14.0) ([#608](https://github.com/home-operations/tuppr/issues/608)) ([e605869](https://github.com/home-operations/tuppr/commit/e605869bbd69e696400058bd4488b072ce061815))
* **mise:** update tool kubectl (1.37.0 → 1.37.1) ([#607](https://github.com/home-operations/tuppr/issues/607)) ([082aeb0](https://github.com/home-operations/tuppr/commit/082aeb08d33f013aa776a51c7a753d23924c206b))
* **mise:** update tool lefthook (2.1.14 → 2.1.15) ([#616](https://github.com/home-operations/tuppr/issues/616)) ([93b4846](https://github.com/home-operations/tuppr/commit/93b4846597d313718139d9b1583b9dd35f7de6f9))
* **mise:** update tool oxfmt (0.68.0 → 0.69.0) ([#603](https://github.com/home-operations/tuppr/issues/603)) ([bc968c7](https://github.com/home-operations/tuppr/commit/bc968c7a356aa221383b767b8ef463e7c02fbca2))
* **mise:** update tool oxfmt (0.69.0 → 0.70.0) ([#604](https://github.com/home-operations/tuppr/issues/604)) ([29cb6ad](https://github.com/home-operations/tuppr/commit/29cb6ad1518e1b110da1637d074b6ec7b7784987))
* **mise:** update tool oxfmt (0.70.0 → 0.71.0) ([#611](https://github.com/home-operations/tuppr/issues/611)) ([6acee1b](https://github.com/home-operations/tuppr/commit/6acee1bab7a858dcee266182573601d96fe1dbbc))
* **mise:** update tool yq (4.53.6 → 4.54.1) ([#615](https://github.com/home-operations/tuppr/issues/615)) ([aaf6c4b](https://github.com/home-operations/tuppr/commit/aaf6c4b7c68a8a8768bce80dfb5564852fc633f8))
* **mise:** upgrade lockfile to format revision 3 ([048e04b](https://github.com/home-operations/tuppr/commit/048e04bfd694f9170919b64177756b7813544028))

## [0.5.7](https://github.com/home-operations/tuppr/compare/0.5.6...0.5.7) (2026-09-20)


### Features

* **go:** update module github.com/onsi/ginkgo/v2 (v2.32.2 → v2.33.0) ([#588](https://github.com/home-operations/tuppr/issues/588)) ([21aab12](https://github.com/home-operations/tuppr/commit/21aab1253c04896b7f24c29aa04742eeb389e330))
* **go:** update module google.golang.org/grpc (v1.83.2 → v1.84.0) ([#589](https://github.com/home-operations/tuppr/issues/589)) ([8200e63](https://github.com/home-operations/tuppr/commit/8200e63fd91cc200e318690a8609dd0f9a8b0a30))
* **talos:** add policy.drainTimeout and stop double-draining with the Drain spec ([#595](https://github.com/home-operations/tuppr/issues/595)) ([d904a50](https://github.com/home-operations/tuppr/commit/d904a5071da1ccf59ff36a5fc4c7c15056b51576))


### Bug Fixes

* **go:** update module github.com/onsi/gomega (v1.43.0 → v1.43.1) ([#587](https://github.com/home-operations/tuppr/issues/587)) ([d12dbc1](https://github.com/home-operations/tuppr/commit/d12dbc179f1e6442d42d16780c42966397c10c5d))
* **talos:** derive the upgrade image from the runtime schematic on the default installer ([#584](https://github.com/home-operations/tuppr/issues/584)) ([bc6db8b](https://github.com/home-operations/tuppr/commit/bc6db8b10fb07a4d4ba21d45be7e93ccaf0e34bd))


### Continuous Integration

* **github-action:** Update github-actions ([#593](https://github.com/home-operations/tuppr/issues/593)) ([58a6619](https://github.com/home-operations/tuppr/commit/58a6619080d564304cdf718795ddbfadacf3a505))


### Miscellaneous Chores

* **github-action:** update action docker/setup-buildx-action (v4.4.0 → v4.4.1) ([#594](https://github.com/home-operations/tuppr/issues/594)) ([951695c](https://github.com/home-operations/tuppr/commit/951695ce7facf35f5fe994e6c2363c3bcb275c9f))
* **github-action:** update action ubuntu (24.04 → 26.04) ([#592](https://github.com/home-operations/tuppr/issues/592)) ([5974401](https://github.com/home-operations/tuppr/commit/597440192a8c39cb7e77b84244e29b9a98984ac0))
* **github-action:** update github-actions ([#591](https://github.com/home-operations/tuppr/issues/591)) ([fcc0746](https://github.com/home-operations/tuppr/commit/fcc0746dea6eb0a06de2905d784ac750d68238af))
* **mise:** update mise tools ([#590](https://github.com/home-operations/tuppr/issues/590)) ([ff7ac32](https://github.com/home-operations/tuppr/commit/ff7ac32da5f7ea28c40b2a444623448693262b8d))
* **mise:** update tool oxfmt (0.67.0 → 0.68.0) ([#586](https://github.com/home-operations/tuppr/issues/586)) ([38718af](https://github.com/home-operations/tuppr/commit/38718afdd9ae2198d90f5961bbc59263d8fdbfb8))

## [0.5.6](https://github.com/home-operations/tuppr/compare/0.5.5...0.5.6) (2026-09-17)


### Bug Fixes

* **container:** update talos group (v1.14.0 → v1.14.1) ([#574](https://github.com/home-operations/tuppr/issues/574)) ([5941f66](https://github.com/home-operations/tuppr/commit/5941f665ad59882c7cf79c3f756866abf0b1b9d0))
* **drain:** wait for evicted pods to terminate before upgrading ([#582](https://github.com/home-operations/tuppr/issues/582)) ([c40af30](https://github.com/home-operations/tuppr/commit/c40af3087f4337303cd14d6379d4b739e0eee81d))
* **go:** update module github.com/go-sprout/sprout (v1.1.1 → v1.1.2) ([#578](https://github.com/home-operations/tuppr/issues/578)) ([646dc5b](https://github.com/home-operations/tuppr/commit/646dc5b443e43588ea70d24d7012c683d5d18190))
* **image:** authenticate the registry availability check ([#583](https://github.com/home-operations/tuppr/issues/583)) ([fb99a52](https://github.com/home-operations/tuppr/commit/fb99a527af52506451875d0cc8ca01f500c65878))


### Continuous Integration

* **e2e:** boot Talos 1.14.0 and upgrade to 1.14.1 ([#572](https://github.com/home-operations/tuppr/issues/572)) ([3defbf4](https://github.com/home-operations/tuppr/commit/3defbf45028e69fd050e3432c22ae5dce6511794))


### Miscellaneous Chores

* **mise:** update tool lefthook (2.1.12 → 2.1.14) ([#580](https://github.com/home-operations/tuppr/issues/580)) ([416231a](https://github.com/home-operations/tuppr/commit/416231ab572253d7f18f5af03711045796c4b80e))
* **mise:** update tool setup-envtest (0.25.0 → 0.25.1) ([#579](https://github.com/home-operations/tuppr/issues/579)) ([ad3cfda](https://github.com/home-operations/tuppr/commit/ad3cfdaf6c41579dfec3d0aa33ca08fc4336f198))

## [0.5.5](https://github.com/home-operations/tuppr/compare/0.5.4...0.5.5) (2026-09-15)


### Bug Fixes

* **config:** honor warn and error for --log-level ([#571](https://github.com/home-operations/tuppr/issues/571)) ([47cdf63](https://github.com/home-operations/tuppr/commit/47cdf637a4808c67c48ee025a59d63fdd0721578))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.32.1 → v2.32.2) ([#565](https://github.com/home-operations/tuppr/issues/565)) ([d11a61c](https://github.com/home-operations/tuppr/commit/d11a61cc5c293c7d4555da8d9de3ccbc69b49f07))
* **go:** update module sigs.k8s.io/controller-runtime (v0.25.0 → v0.25.1) ([#569](https://github.com/home-operations/tuppr/issues/569)) ([3cd4b81](https://github.com/home-operations/tuppr/commit/3cd4b818a3f1a6acb0c4422daf82e09e5e1ffe7e))


### Miscellaneous Chores

* **mise:** update mise tools ([#567](https://github.com/home-operations/tuppr/issues/567)) ([2121455](https://github.com/home-operations/tuppr/commit/2121455053c20d677326f1f87798ded3f2d9f73e))
* **mise:** update mise tools ([#568](https://github.com/home-operations/tuppr/issues/568)) ([aaf8cad](https://github.com/home-operations/tuppr/commit/aaf8cadfdf210d5e83a5ad86645dfa6e331e5305))
* **mise:** update tool aqua:astral-sh/uv (0.12.9 → 0.12.10) ([#563](https://github.com/home-operations/tuppr/issues/563)) ([33fa14a](https://github.com/home-operations/tuppr/commit/33fa14a13eff6db2407101b7ce10d311014a0ed3))
* **mise:** update tool go:golang.org/x/vuln/cmd/govulncheck (1.7.0 → v1.8.0) ([#564](https://github.com/home-operations/tuppr/issues/564)) ([a852d87](https://github.com/home-operations/tuppr/commit/a852d87d7c7a970bb4e1da0ee20e537201ca3098))
* **mise:** update tool oxfmt (0.66.0 → 0.67.0) ([#566](https://github.com/home-operations/tuppr/issues/566)) ([2dec1b7](https://github.com/home-operations/tuppr/commit/2dec1b7349f51d9b6353f00f24a0e5f592f8ed6c))
* **mise:** update tool setup-envtest (0.24.1 → 0.25.0) ([#561](https://github.com/home-operations/tuppr/issues/561)) ([25bef1a](https://github.com/home-operations/tuppr/commit/25bef1aeb471255ca3bf537fbf75df73ea795cc9))

## [0.5.4](https://github.com/home-operations/tuppr/compare/0.5.3...0.5.4) (2026-09-06)


### Features

* **chart:** add option to set revisionHistoryLimit ([#560](https://github.com/home-operations/tuppr/issues/560)) ([a58e14f](https://github.com/home-operations/tuppr/commit/a58e14f196b6c6bb3270cf84f74d5c4f91cc82ee))
* **go:** update module sigs.k8s.io/controller-runtime (v0.24.1 → v0.25.0) ([#552](https://github.com/home-operations/tuppr/issues/552)) ([6a07227](https://github.com/home-operations/tuppr/commit/6a07227ce8d13b7e7b519570a268f5eb1a426f52))


### Bug Fixes

* **go:** update module github.com/google/go-containerregistry (v0.22.0 → v0.22.1) ([#555](https://github.com/home-operations/tuppr/issues/555)) ([df17262](https://github.com/home-operations/tuppr/commit/df17262b91d946502275cda39a8311eea3950d0d))


### Miscellaneous Chores

* **github-action:** update action actions/deploy-pages (v5.0.0 → v5.0.1) ([#557](https://github.com/home-operations/tuppr/issues/557)) ([edebc03](https://github.com/home-operations/tuppr/commit/edebc03a01fda4e06f21a1ac58679ad43215af51))
* **mise:** update tool aqua:astral-sh/uv (0.12.7 → 0.12.8) ([#553](https://github.com/home-operations/tuppr/issues/553)) ([5f78fb8](https://github.com/home-operations/tuppr/commit/5f78fb8f66c41dcbc2c000cf27db92961d017b00))
* **mise:** update tool aqua:astral-sh/uv (0.12.8 → 0.12.9) ([#559](https://github.com/home-operations/tuppr/issues/559)) ([d20a87b](https://github.com/home-operations/tuppr/commit/d20a87b2d59615829e5d0f0feafb3bec8c04dafb))
* **mise:** update tool go (1.26.6 → 1.27.1) ([#558](https://github.com/home-operations/tuppr/issues/558)) ([2b3aea6](https://github.com/home-operations/tuppr/commit/2b3aea675792409d16b4b3287827e19949560f47))
* **mise:** update tool oxfmt (0.65.0 → 0.66.0) ([#556](https://github.com/home-operations/tuppr/issues/556)) ([97f4c7f](https://github.com/home-operations/tuppr/commit/97f4c7f463e0002fc45d25203c7b92cf6e5aa9f1))

## [0.5.3](https://github.com/home-operations/tuppr/compare/0.5.2...0.5.3) (2026-09-03)


### Features

* **container:** update image ghcr.io/siderolabs/talos (v1.13.9 → v1.14.0) ([#551](https://github.com/home-operations/tuppr/issues/551)) ([38e0518](https://github.com/home-operations/tuppr/commit/38e051872d941c4901c7c452ee5589aae636192d))
* **go:** update module github.com/onsi/gomega (v1.42.1 → v1.43.0) ([#536](https://github.com/home-operations/tuppr/issues/536)) ([ff51018](https://github.com/home-operations/tuppr/commit/ff510183483184aec06b714b5ab8601a3fdddbb6))


### Bug Fixes

* **go:** update module github.com/cosi-project/runtime (v1.16.2 → v1.16.3) ([#543](https://github.com/home-operations/tuppr/issues/543)) ([aa712db](https://github.com/home-operations/tuppr/commit/aa712dbdcab3ff5d2cfbb3513bd74ec09ea511ff))
* **go:** update module github.com/unraid/apprise-go (v0.3.2 → v0.3.3) ([#545](https://github.com/home-operations/tuppr/issues/545)) ([31c283d](https://github.com/home-operations/tuppr/commit/31c283d48b0737f197928b2f74d9cd300a80e6c8))
* **talos:** move the generic installer to the Image Factory for 1.14 ([#549](https://github.com/home-operations/tuppr/issues/549)) ([f25d2b5](https://github.com/home-operations/tuppr/commit/f25d2b546a3ce2cf79c7c0c28446608ea0eaa263))
* use siderolabs/talos image for renovate bumps examples ([#547](https://github.com/home-operations/tuppr/issues/547)) ([002ab09](https://github.com/home-operations/tuppr/commit/002ab09e3335981dc745344400c088579dbceb66))


### Continuous Integration

* **e2e:** drop the legacy action leg now that Talos 1.14 is released ([#548](https://github.com/home-operations/tuppr/issues/548)) ([882d8a9](https://github.com/home-operations/tuppr/commit/882d8a9cb80f13d47613b7edf753db107f0a2cdb))


### Miscellaneous Chores

* **github-action:** update action jdx/mise-action (v4.2.5 → v4.3.0) ([#537](https://github.com/home-operations/tuppr/issues/537)) ([cedb96f](https://github.com/home-operations/tuppr/commit/cedb96f2990b46cbab838abb70568004a7541f43))
* **mise:** update mise tools ([#541](https://github.com/home-operations/tuppr/issues/541)) ([74b457e](https://github.com/home-operations/tuppr/commit/74b457e6f66ecabb6a886c3da21b010331c15655))
* **mise:** update tool aqua:astral-sh/uv (0.12.5 → 0.12.6) ([#538](https://github.com/home-operations/tuppr/issues/538)) ([3b23089](https://github.com/home-operations/tuppr/commit/3b23089a00551344e7fe9d9a8aab58a780e54345))
* **mise:** update tool kind (0.32.0 → 0.33.0) ([#540](https://github.com/home-operations/tuppr/issues/540)) ([47ebd2c](https://github.com/home-operations/tuppr/commit/47ebd2c6233a7c90fb05d85a6e63c4bdfcdc78cf))
* **mise:** update tool kubectl (1.36.4 → 1.37.0) ([#539](https://github.com/home-operations/tuppr/issues/539)) ([49a290b](https://github.com/home-operations/tuppr/commit/49a290b98799197d5a04e5d32d09e1127d7f79ff))
* **mise:** update tool lefthook (2.1.11 → 2.1.12) ([#542](https://github.com/home-operations/tuppr/issues/542)) ([c5520a2](https://github.com/home-operations/tuppr/commit/c5520a2f8cdac714ce31078fe634c62cf222547c))
* **mise:** update tool oxfmt (0.64.0 → 0.65.0) ([#534](https://github.com/home-operations/tuppr/issues/534)) ([9a10e67](https://github.com/home-operations/tuppr/commit/9a10e67f200b274fe7dc7176a8428a7cefc4feb0))
* **mise:** update tool zizmor (1.29.0 → 1.30.0) ([#546](https://github.com/home-operations/tuppr/issues/546)) ([d73cff9](https://github.com/home-operations/tuppr/commit/d73cff92e1c0e2b0eb12ca224fd170cfe7e5f796))

## [0.5.2](https://github.com/home-operations/tuppr/compare/0.5.1...0.5.2) (2026-08-27)


### Features

* **container:** update image ghcr.io/siderolabs/kubelet (v1.36.4 → v1.37.0) ([#531](https://github.com/home-operations/tuppr/issues/531)) ([fe49098](https://github.com/home-operations/tuppr/commit/fe49098b58b6c25be977443c4cb4e45cc5eb5cb0))
* **go:** update kubernetes monorepo (v0.36.4 → v0.37.0) ([#527](https://github.com/home-operations/tuppr/issues/527)) ([89aa3de](https://github.com/home-operations/tuppr/commit/89aa3de406ec7a3519134c79c0f4c9da7f6e6c41))
* **go:** update module github.com/google/go-containerregistry (v0.21.9 → v0.22.0) ([#525](https://github.com/home-operations/tuppr/issues/525)) ([223e6ff](https://github.com/home-operations/tuppr/commit/223e6ff3169783ff6338150bca3ead810e7ff845))


### Bug Fixes

* **controller:** judge Job outcome by the JobFailed condition, not Failed vs backoffLimit ([#532](https://github.com/home-operations/tuppr/issues/532)) ([7de0439](https://github.com/home-operations/tuppr/commit/7de043980a8e65f991d7933ca1a422bf9f17a2f4))


### Documentation

* **agents:** derive Go version from go.mod ([5cd3e98](https://github.com/home-operations/tuppr/commit/5cd3e98c318e9b20f7e587754ce3a62cb7322e54))


### Miscellaneous Chores

* **crd:** regenerate manifests for k8s.io/api v0.37.0 ([#533](https://github.com/home-operations/tuppr/issues/533)) ([2f6ccf2](https://github.com/home-operations/tuppr/commit/2f6ccf27e7bb7a46338e075ebc3495b15bd80b7b))
* **mise:** update tool aqua:dadav/helm-schema (0.23.4 → 0.23.5) ([#529](https://github.com/home-operations/tuppr/issues/529)) ([78a900b](https://github.com/home-operations/tuppr/commit/78a900bb29002bb24af0fbb0157c4c45fcdc574e))

## [0.5.1](https://github.com/home-operations/tuppr/compare/0.5.0...0.5.1) (2026-08-27)


### Features

* **go:** update module github.com/go-sprout/sprout (v1.0.3 → v1.1.0) ([#503](https://github.com/home-operations/tuppr/issues/503)) ([7d83dbb](https://github.com/home-operations/tuppr/commit/7d83dbb31a094fc2a5240202353f7fbc974c2480))
* **go:** update module github.com/google/cel-go (v0.31.0 → v0.32.0) ([#512](https://github.com/home-operations/tuppr/issues/512)) ([e532fd9](https://github.com/home-operations/tuppr/commit/e532fd9dd21375198aabc08bec45095698cbdee2))
* **go:** update module github.com/netresearch/go-cron (v0.15.1 → v0.16.0) ([#526](https://github.com/home-operations/tuppr/issues/526)) ([785214e](https://github.com/home-operations/tuppr/commit/785214e88267837a01a763920147e1251d704134))
* **go:** update module github.com/stretchr/testify (v1.11.1 → v1.12.1) ([#509](https://github.com/home-operations/tuppr/issues/509)) ([df4be78](https://github.com/home-operations/tuppr/commit/df4be7827c25fd2a0882e9b650c89935d264bcb6))


### Bug Fixes

* **container:** update image ghcr.io/siderolabs/kubelet (v1.36.3 → v1.36.4) ([#514](https://github.com/home-operations/tuppr/issues/514)) ([8b8c587](https://github.com/home-operations/tuppr/commit/8b8c587fe0ff2993d6e8ce78dec29f67a9414054))
* **container:** update talos group ([#511](https://github.com/home-operations/tuppr/issues/511)) ([756609d](https://github.com/home-operations/tuppr/commit/756609dfc2a1d349448af65e3844ffb35462ac0f))
* drop UPX compression, packed binaries segfault (upx/upx[#18902](https://github.com/home-operations/tuppr/issues/18902)) ([#528](https://github.com/home-operations/tuppr/issues/528)) ([2c5a024](https://github.com/home-operations/tuppr/commit/2c5a024c76bcc9917300db2145d50688ce0cd6c3))
* **go:** update kubernetes monorepo (v0.36.3 → v0.36.4) ([#515](https://github.com/home-operations/tuppr/issues/515)) ([dce08fb](https://github.com/home-operations/tuppr/commit/dce08fb10f4ec093891c85f8c34bb0734b872ad3))
* **go:** update module github.com/go-sprout/sprout (v1.1.0 → v1.1.1) ([#516](https://github.com/home-operations/tuppr/issues/516)) ([f92ef37](https://github.com/home-operations/tuppr/commit/f92ef37893a0931782e73661fa9a8455fd1ac396))
* **go:** update module github.com/unraid/apprise-go (v0.3.0 → v0.3.1) ([#497](https://github.com/home-operations/tuppr/issues/497)) ([a7218f8](https://github.com/home-operations/tuppr/commit/a7218f874923e8bc51904936947ca4622c976a15))
* **go:** update module github.com/unraid/apprise-go (v0.3.1 → v0.3.2) ([#502](https://github.com/home-operations/tuppr/issues/502)) ([9cbffb1](https://github.com/home-operations/tuppr/commit/9cbffb15604849534f8314155a0fc64e6c7a05a9))
* **go:** update module google.golang.org/grpc (v1.83.0 → v1.83.1) ([#510](https://github.com/home-operations/tuppr/issues/510)) ([47a8612](https://github.com/home-operations/tuppr/commit/47a861254917f010bb4f5125b9e35556622af13c))
* **go:** update module google.golang.org/grpc (v1.83.1 → v1.83.2) ([#524](https://github.com/home-operations/tuppr/issues/524)) ([6c0a396](https://github.com/home-operations/tuppr/commit/6c0a396687ebead47e6c7240654e2ee6dbac69de))


### Documentation

* describe the pinned go directive policy ([#505](https://github.com/home-operations/tuppr/issues/505)) ([cbe8de5](https://github.com/home-operations/tuppr/commit/cbe8de5bee8fff85303f29a1aa1546ea33a6a426))


### Miscellaneous Chores

* **github-action:** update action docker/github-builder (v1.16.0 → v1.17.0) ([#523](https://github.com/home-operations/tuppr/issues/523)) ([ccf5a78](https://github.com/home-operations/tuppr/commit/ccf5a781d3de9c03e1067eb7ff68521a1e2f43e7))
* **github-action:** update action docker/setup-buildx-action (v4.2.0 → v4.3.0) ([#519](https://github.com/home-operations/tuppr/issues/519)) ([0d9914f](https://github.com/home-operations/tuppr/commit/0d9914fc3c6f48947e12c6dd595d331b2946d232))
* **github-action:** update action jdx/mise-action (v4.2.4 → v4.2.5) ([#504](https://github.com/home-operations/tuppr/issues/504)) ([659fe91](https://github.com/home-operations/tuppr/commit/659fe915d4311f94a4f4e26da1a5d870f1b4bc88))
* **mise:** update mise tools ([#507](https://github.com/home-operations/tuppr/issues/507)) ([4169c3a](https://github.com/home-operations/tuppr/commit/4169c3a9887ade15383985f89b2a106cb526d77a))
* **mise:** update mise tools ([#521](https://github.com/home-operations/tuppr/issues/521)) ([a3b4a4c](https://github.com/home-operations/tuppr/commit/a3b4a4c7259cbdf3849818a5687160c783bf65e0))
* **mise:** update tool go (1.26.5 → 1.26.6) ([#508](https://github.com/home-operations/tuppr/issues/508)) ([1fd2959](https://github.com/home-operations/tuppr/commit/1fd2959314347c291764d8002dab56392d064fca))
* **mise:** update tool go:golang.org/x/vuln/cmd/govulncheck (1.6.0 → v1.7.0) ([#501](https://github.com/home-operations/tuppr/issues/501)) ([7921254](https://github.com/home-operations/tuppr/commit/792125417e699f6555d7e2a768efb0733beea5c3))
* **mise:** Update tool oxfmt (0.62.0 → 0.63.0) ([#498](https://github.com/home-operations/tuppr/issues/498)) ([47ba776](https://github.com/home-operations/tuppr/commit/47ba7760d2f1894fd9cf041d82219341728d3f70))
* **mise:** update tool oxfmt (0.63.0 → 0.64.0) ([#517](https://github.com/home-operations/tuppr/issues/517)) ([8cd5dd8](https://github.com/home-operations/tuppr/commit/8cd5dd8b061f371a90005940388fa26c8258359d))
* **mise:** update tool yq (4.53.3 → 4.53.4) ([#518](https://github.com/home-operations/tuppr/issues/518)) ([e47d8d2](https://github.com/home-operations/tuppr/commit/e47d8d20396b52bf01404960917df1254881c443))

## [0.5.0](https://github.com/home-operations/tuppr/compare/0.4.7...0.5.0) (2026-08-12)


### ⚠ BREAKING CHANGES

* **go:** Update module github.com/google/cel-go (v0.30.0 → v0.31.0) ([#489](https://github.com/home-operations/tuppr/issues/489))
* **go:** Update module github.com/unraid/apprise-go (v0.2.8 → v0.3.0) ([#488](https://github.com/home-operations/tuppr/issues/488))

### Features

* **go:** Update module github.com/google/cel-go (v0.30.0 → v0.31.0) ([#489](https://github.com/home-operations/tuppr/issues/489)) ([0d63149](https://github.com/home-operations/tuppr/commit/0d6314999e61a1b2c4b04393a315913d640e97b7))
* **go:** Update module github.com/unraid/apprise-go (v0.2.8 → v0.3.0) ([#488](https://github.com/home-operations/tuppr/issues/488)) ([c2c4b4b](https://github.com/home-operations/tuppr/commit/c2c4b4b314b3ebf0d0561346e47271bdada780b6))


### Bug Fixes

* **go:** update module github.com/google/go-containerregistry (v0.21.8 → v0.21.9) ([#484](https://github.com/home-operations/tuppr/issues/484)) ([8557567](https://github.com/home-operations/tuppr/commit/8557567eecb1daf87e6c809f565ed1a0d1065c14))
* **go:** update module github.com/onsi/ginkgo/v2 (v2.32.0 → v2.32.1) ([#495](https://github.com/home-operations/tuppr/issues/495)) ([9606478](https://github.com/home-operations/tuppr/commit/96064784ed43753747da368157d3995f660f846e))
* **go:** update module google.golang.org/protobuf (f2248ac → 644d026) ([#485](https://github.com/home-operations/tuppr/issues/485)) ([8228038](https://github.com/home-operations/tuppr/commit/8228038d31e06309de9ff5e3ae8eb329d6e96e47))
* **go:** update module google.golang.org/protobuf (v1.36.12-0.20260806062936-644d0267c26e → v1.36.12) ([#493](https://github.com/home-operations/tuppr/issues/493)) ([d9b0e79](https://github.com/home-operations/tuppr/commit/d9b0e795733d4779fd2336745b95f748bb0b2e42))
* **metrics:** keep alert-backing metric series alive across restarts ([#496](https://github.com/home-operations/tuppr/issues/496)) ([8cabe0c](https://github.com/home-operations/tuppr/commit/8cabe0cdb36941e4670cd293fc4fb42dd1afcb98))


### Continuous Integration

* **github-action:** Update action docker/github-builder (v1.15.0 → v1.16.0) ([#490](https://github.com/home-operations/tuppr/issues/490)) ([08cc9d1](https://github.com/home-operations/tuppr/commit/08cc9d15452b356f8fddf21a18c592e3b3725c09))
* **github-action:** Update action jdx/mise-action (v4.2.3 → v4.2.4) ([#475](https://github.com/home-operations/tuppr/issues/475)) ([c299b3a](https://github.com/home-operations/tuppr/commit/c299b3a69b98c34c1c70926d5a5f82518a49fd6f))


### Miscellaneous Chores

* **mise:** Update mise tools ([#491](https://github.com/home-operations/tuppr/issues/491)) ([5ac3708](https://github.com/home-operations/tuppr/commit/5ac370818717d6ea07ab84eec5f621ddf87a3be8))
* **mise:** Update tool aqua:astral-sh/uv (0.12.2 → 0.12.3) ([#494](https://github.com/home-operations/tuppr/issues/494)) ([1acd954](https://github.com/home-operations/tuppr/commit/1acd95466a8dea4a88c45b22efba83d31578c5e1))
* **mise:** Update tool oxfmt (0.61.0 → 0.62.0) ([#487](https://github.com/home-operations/tuppr/issues/487)) ([89a1e2d](https://github.com/home-operations/tuppr/commit/89a1e2d95d9c5cdc628cbb42b8b95e2083b5c806))

## [0.4.7](https://github.com/home-operations/tuppr/compare/0.4.6...0.4.7) (2026-08-05)


### Features

* emit health check events on upgrade CRs ([#481](https://github.com/home-operations/tuppr/issues/481)) ([3347d78](https://github.com/home-operations/tuppr/commit/3347d7838cffd4cf4a8d3cea3966e487ce5fd94f))


### Bug Fixes

* **container:** update image ghcr.io/siderolabs/installer (v1.13.7 → v1.13.8) ([#476](https://github.com/home-operations/tuppr/issues/476)) ([6d851e0](https://github.com/home-operations/tuppr/commit/6d851e0ea979e46f20e5f50abb0707f27c1447aa))
* **talosupgrade:** derive factory image from runtime metadata ([#480](https://github.com/home-operations/tuppr/issues/480)) ([3605350](https://github.com/home-operations/tuppr/commit/3605350941cc0cceee4e368acf87cd2d949d5abc))
* **talosupgrade:** fail off-target jobs before reboot timeout ([#477](https://github.com/home-operations/tuppr/issues/477)) ([6c2f92b](https://github.com/home-operations/tuppr/commit/6c2f92bfa4f7dd65d32c5bb71bdcc238aaae4967))


### Documentation

* add AGENTS.md with Go conventions ([#468](https://github.com/home-operations/tuppr/issues/468)) ([f5fb735](https://github.com/home-operations/tuppr/commit/f5fb735cae5a3b5103f14ed9b05bfb94e2e3d435))


### Continuous Integration

* **github-action:** Update action docker/login-action (v4.5.2 → v4.6.0) ([#467](https://github.com/home-operations/tuppr/issues/467)) ([6e9c356](https://github.com/home-operations/tuppr/commit/6e9c35695e85525a0aec7c150a9085df0b6897fc))
* **github-action:** Update action home-operations/.github/actions/workflow-lint (v1.0.2 → v1.0.3) ([#474](https://github.com/home-operations/tuppr/issues/474)) ([64de4a7](https://github.com/home-operations/tuppr/commit/64de4a70716d2a4d01bbd13f86533bcfa3ecf567))
* update shared actions and use self-repository syntax ([#471](https://github.com/home-operations/tuppr/issues/471)) ([0dc51af](https://github.com/home-operations/tuppr/commit/0dc51af00a39d1c800e1e1b09d6b2707c0f4a627))
* wire govulncheck into mise and CI ([#473](https://github.com/home-operations/tuppr/issues/473)) ([a6481f7](https://github.com/home-operations/tuppr/commit/a6481f7c7b3bc3cbb6974dd35b3803157bf72f7f))


### Miscellaneous Chores

* **mise:** prune lockfile to used platforms ([#472](https://github.com/home-operations/tuppr/issues/472)) ([d6813ca](https://github.com/home-operations/tuppr/commit/d6813caa6693d5ccc2af73d0973bf1e476a0bc98))
* **mise:** Update tool zizmor (1.28.0 → 1.29.0) ([#470](https://github.com/home-operations/tuppr/issues/470)) ([481314b](https://github.com/home-operations/tuppr/commit/481314b6267e1e28d5336d682a0066cc09d140e9))

## [0.4.6](https://github.com/home-operations/tuppr/compare/0.4.5...0.4.6) (2026-08-01)


### Bug Fixes

* **status:** keep conditions and history truthful ([#466](https://github.com/home-operations/tuppr/issues/466)) ([2f85931](https://github.com/home-operations/tuppr/commit/2f859314eb9251c1fe2cb1d170de99dac8c25f1c))


### Miscellaneous Chores

* **release-please:** standardize the release pull request title pattern ([#464](https://github.com/home-operations/tuppr/issues/464)) ([14e1955](https://github.com/home-operations/tuppr/commit/14e1955ca19c7f67f7a1a9ab692cfdbf6a57c680))

## [0.4.5](https://github.com/home-operations/tuppr/compare/0.4.4...0.4.5) (2026-08-01)


### Features

* **prepull:** fail stalled pulls fast, surface and back off failure streaks ([#462](https://github.com/home-operations/tuppr/issues/462)) ([c15b955](https://github.com/home-operations/tuppr/commit/c15b955cc4598620b6b0b2e61d5622c00ccb99d1))


### Miscellaneous Chores

* **deps:** lock file maintenance (pep621) ([#461](https://github.com/home-operations/tuppr/issues/461)) ([097c160](https://github.com/home-operations/tuppr/commit/097c160798fd558cd74ec2c790183d8819d9b699))

## [0.4.4](https://github.com/home-operations/tuppr/compare/0.4.3...0.4.4) (2026-07-31)


### Features

* **go:** update module google.golang.org/grpc (v1.82.1 → v1.83.0) ([#446](https://github.com/home-operations/tuppr/issues/446)) ([f9419a6](https://github.com/home-operations/tuppr/commit/f9419a6ed07b769879eeecd5b4148a8329d5475a))
* support Talos 1.14 upgrades end to end ([#453](https://github.com/home-operations/tuppr/issues/453)) ([087388d](https://github.com/home-operations/tuppr/commit/087388d6a828712641c76c32e5d613200236447e))


### Bug Fixes

* **ci:** key the lint cache on the toolchain and drop the prefix fallback ([#448](https://github.com/home-operations/tuppr/issues/448)) ([ef37fdb](https://github.com/home-operations/tuppr/commit/ef37fdb53127372ca77f609d179f35b7e8f4ed83))
* **go:** update module github.com/google/go-containerregistry (v0.21.7 → v0.21.8) ([#454](https://github.com/home-operations/tuppr/issues/454)) ([17ef959](https://github.com/home-operations/tuppr/commit/17ef95946e52da016537eb2fd997d3a50482cffc))


### Continuous Integration

* **e2e:** adopt talosctl-cluster-action v0.1.6 ([#452](https://github.com/home-operations/tuppr/issues/452)) ([7fd237f](https://github.com/home-operations/tuppr/commit/7fd237fb54a84caf2c8ba5f040e295aeabba3f98))
* **github-action:** Update action actions/stale (v10.4.0 → v11.0.0) ([#450](https://github.com/home-operations/tuppr/issues/450)) ([70d3717](https://github.com/home-operations/tuppr/commit/70d3717de998ba785368f5de81c4979c9f955386))
* **github-action:** Update action docker/github-builder (v1.14.0 → v1.15.0) ([#447](https://github.com/home-operations/tuppr/issues/447)) ([10b33dd](https://github.com/home-operations/tuppr/commit/10b33dd6fb995cb68e5226f78f1a6cf6aa7cee5c))
* **github-action:** Update action docker/login-action (v4.5.1 → v4.5.2) ([#451](https://github.com/home-operations/tuppr/issues/451)) ([fe223f7](https://github.com/home-operations/tuppr/commit/fe223f7b3a54b3a0ed7cb9018f07a53833c9106d))


### Miscellaneous Chores

* **mise:** Update tool aqua:astral-sh/uv (0.12.0 → 0.12.1) ([#456](https://github.com/home-operations/tuppr/issues/456)) ([5c02a0d](https://github.com/home-operations/tuppr/commit/5c02a0d2b5c3be4420a5f2612917d61fcaa1652c))

## [0.4.3](https://github.com/home-operations/tuppr/compare/0.4.2...0.4.3) (2026-07-29)


### Features

* pre-pull the Talos installer image before starting a run ([#445](https://github.com/home-operations/tuppr/issues/445)) ([224074f](https://github.com/home-operations/tuppr/commit/224074fa8600e62aceb44c0b0cafdf37b4c52b4e))


### Bug Fixes

* **go:** update module github.com/netresearch/go-cron (v0.15.0 → v0.15.1) ([#441](https://github.com/home-operations/tuppr/issues/441)) ([dcb45da](https://github.com/home-operations/tuppr/commit/dcb45da2aaff67bedaedf6e68fecb5a1d45af59e))


### Continuous Integration

* build the e2e image once and hand it to every leg ([#442](https://github.com/home-operations/tuppr/issues/442)) ([562e9ac](https://github.com/home-operations/tuppr/commit/562e9ac900c24672948a4e9e4099326cb12683c9))
* **github-action:** Update action jdx/mise-action (v4.2.2 → v4.2.3) ([#437](https://github.com/home-operations/tuppr/issues/437)) ([0e13632](https://github.com/home-operations/tuppr/commit/0e136327ce97dc35e90cdf0d1c2f8c2cae96dff3))


### Miscellaneous Chores

* **mise:** Update tool aqua:astral-sh/uv (0.11.32 → 0.12.0) ([#440](https://github.com/home-operations/tuppr/issues/440)) ([caf8759](https://github.com/home-operations/tuppr/commit/caf87595455a6f8b5a8784c6b486fd1914e239bb))
* standardize release-please changelog sections ([#438](https://github.com/home-operations/tuppr/issues/438)) ([0d719dd](https://github.com/home-operations/tuppr/commit/0d719dd7191ac9cb54e6f0456d4f9537c03343f1))

## [0.4.2](https://github.com/home-operations/tuppr/compare/0.4.1...0.4.2) (2026-07-27)


### Features

* **chart:** add deploymentAnnotations value ([#436](https://github.com/home-operations/tuppr/issues/436)) ([c07554a](https://github.com/home-operations/tuppr/commit/c07554ad5ed5d4b6e36ce2328eb97dc755284e22))
* **go:** update module github.com/google/cel-go (v0.29.2 → v0.30.0) ([#429](https://github.com/home-operations/tuppr/issues/429)) ([8443ea5](https://github.com/home-operations/tuppr/commit/8443ea53c59183d96720d0c9bd43e2488c314d5a))


### Bug Fixes

* delete core dump ([36b02a4](https://github.com/home-operations/tuppr/commit/36b02a4db2ee00765a520771837cba958ed57ece))
* **go:** update module github.com/prometheus/client_golang (v1.24.0 → v1.24.1) ([#418](https://github.com/home-operations/tuppr/issues/418)) ([1f47fc5](https://github.com/home-operations/tuppr/commit/1f47fc56b2c996fc98f98fc883853268046bae7c))


### Miscellaneous Chores

* **github-release:** Update release helm-unittest/helm-unittest (v1.1.1 → v1.1.2) ([#422](https://github.com/home-operations/tuppr/issues/422)) ([981e2ea](https://github.com/home-operations/tuppr/commit/981e2eade7fca4314044d2681f9f9715e84e391b))
* **mise:** Update tool aqua:astral-sh/uv (0.11.31 → 0.11.32) ([#420](https://github.com/home-operations/tuppr/issues/420)) ([a9f06c0](https://github.com/home-operations/tuppr/commit/a9f06c0d59a8db63a276507b20d033c88b60abf6))
* **mise:** Update tool oxfmt (0.60.0 → 0.61.0) ([#435](https://github.com/home-operations/tuppr/issues/435)) ([bc9743e](https://github.com/home-operations/tuppr/commit/bc9743e179eacaca4016b7cd36e7db5399af7f00))

## [0.4.1](https://github.com/home-operations/tuppr/compare/0.4.0...0.4.1) (2026-07-23)


### Features

* **talosupgrade:** lease-based Alertmanager silence during upgrade runs ([#416](https://github.com/home-operations/tuppr/issues/416)) ([00a8ffd](https://github.com/home-operations/tuppr/commit/00a8ffd7a806fe7e029f77b1fb34774183e06754))


### Bug Fixes

* **container:** update image ghcr.io/siderolabs/kubelet (v1.36.2 → v1.36.3) ([#411](https://github.com/home-operations/tuppr/issues/411)) ([1c2258f](https://github.com/home-operations/tuppr/commit/1c2258f1ce07436aa57a27489b875ef54f07aeb4))
* **deps:** update kubernetes monorepo (v0.36.2 → v0.36.3) ([#408](https://github.com/home-operations/tuppr/issues/408)) ([69a12e0](https://github.com/home-operations/tuppr/commit/69a12e0227bb511abaa0ca4c4732d7438214b0ce))
* **helm:** stamp Chart.yaml version on release ([#414](https://github.com/home-operations/tuppr/issues/414)) ([a769302](https://github.com/home-operations/tuppr/commit/a769302f5b9fbcabd4d4034108f68279d0915f99))
* **release:** use the generic updater for Chart.yaml stamping ([#415](https://github.com/home-operations/tuppr/issues/415)) ([a64bd11](https://github.com/home-operations/tuppr/commit/a64bd11e8b4aeef3ce0f9eecbd2238ac230ee640))
* **talos:** handle unreachable nodes without stack-trace log spam ([#413](https://github.com/home-operations/tuppr/issues/413)) ([313dec8](https://github.com/home-operations/tuppr/commit/313dec80bc3420771faba7c6ca73e195d24274c1))


### Miscellaneous Chores

* **mise:** Update tool kubectl (1.36.2 → 1.36.3) ([#407](https://github.com/home-operations/tuppr/issues/407)) ([38a7513](https://github.com/home-operations/tuppr/commit/38a7513fb831171e662fef9a7f28a1ad284a8cd5))

## [0.4.0](https://github.com/home-operations/tuppr/compare/0.3.3...0.4.0) (2026-07-22)


### ⚠ BREAKING CHANGES

* **notification:** apprise-go backend + customizable templates ([#404](https://github.com/home-operations/tuppr/issues/404))

### Features

* **notification:** apprise-go backend + customizable templates ([#404](https://github.com/home-operations/tuppr/issues/404)) ([171a7bf](https://github.com/home-operations/tuppr/commit/171a7bf335eaaf720af7fbe0ddcd7133b8f1d39d))


### Documentation

* add MkDocs Material site and trim README ([#405](https://github.com/home-operations/tuppr/issues/405)) ([a8fce64](https://github.com/home-operations/tuppr/commit/a8fce647a7bc96e812a4195ab58afbd29cd97279))


### Miscellaneous Chores

* **mise:** Update tool aqua:astral-sh/uv (0.11.29 → 0.11.31) ([#406](https://github.com/home-operations/tuppr/issues/406)) ([95e4955](https://github.com/home-operations/tuppr/commit/95e495587d21d3b3930dcee63f848ddeb585ef83))
* **mise:** Update tool oxfmt (0.59.0 → 0.60.0) ([#403](https://github.com/home-operations/tuppr/issues/403)) ([f171506](https://github.com/home-operations/tuppr/commit/f171506afeaa1c508cc75ec1a254141b86d270ab))
* **mise:** Update tool zizmor (1.27.0 → 1.28.0) ([#401](https://github.com/home-operations/tuppr/issues/401)) ([f333b5e](https://github.com/home-operations/tuppr/commit/f333b5e7dd5e33290783d386954ed93fe692b2ad))

## [0.3.3](https://github.com/home-operations/tuppr/compare/0.3.2...0.3.3) (2026-07-21)


### Features

* **deps:** update module github.com/prometheus/client_golang (v1.23.2 → v1.24.0) ([#391](https://github.com/home-operations/tuppr/issues/391)) ([5e00779](https://github.com/home-operations/tuppr/commit/5e007795a6163178e236542aaeb5ca422250559f))


### Bug Fixes

* **container:** update talos group (v1.13.6 → v1.13.7) ([#399](https://github.com/home-operations/tuppr/issues/399)) ([ed62a17](https://github.com/home-operations/tuppr/commit/ed62a175cf59ece715f4e73eaa5518660674f192))
* **deps:** update module github.com/go-logr/logr (v1.4.3 → v1.4.4) ([#394](https://github.com/home-operations/tuppr/issues/394)) ([9c2c9d9](https://github.com/home-operations/tuppr/commit/9c2c9d951e8358c9efeb5095e05db5d3bba4cf35))


### Styles

* match .github editorconfig and reflow markdown yaml to 2-space ([#393](https://github.com/home-operations/tuppr/issues/393)) ([e067556](https://github.com/home-operations/tuppr/commit/e067556726f4f539a0d57b74d1c3b58b1fe6253c))


### Miscellaneous Chores

* **mise:** Update tool cosign (3.1.1 → 3.1.2) ([#388](https://github.com/home-operations/tuppr/issues/388)) ([3a6a917](https://github.com/home-operations/tuppr/commit/3a6a917f6121a5c7dbd5090dd8c19cd277f11bc7))
* **renovate:** group Talos updates ([#398](https://github.com/home-operations/tuppr/issues/398)) ([facac29](https://github.com/home-operations/tuppr/commit/facac29d1b6557afa5cfc9ab7d578c02c205ad68))

## [0.3.2](https://github.com/home-operations/tuppr/compare/0.3.1...0.3.2) (2026-07-16)


### Bug Fixes

* **deps:** update module google.golang.org/grpc (v1.82.0 → v1.82.1) ([#384](https://github.com/home-operations/tuppr/issues/384)) ([8830b15](https://github.com/home-operations/tuppr/commit/8830b159fa8412e86fdefd015704d88b2f3626fb))
* **talosupgrade:** let schematic annotation override runtime schematic ([#386](https://github.com/home-operations/tuppr/issues/386)) ([943234f](https://github.com/home-operations/tuppr/commit/943234fce8d7337736521ed08bf06ab51122272b))

## [0.3.1](https://github.com/home-operations/tuppr/compare/0.3.0...0.3.1) (2026-07-14)


### Bug Fixes

* **container:** update image ghcr.io/siderolabs/installer (v1.13.5 → v1.13.6) ([#377](https://github.com/home-operations/tuppr/issues/377)) ([48bd359](https://github.com/home-operations/tuppr/commit/48bd3592192f7308fe5df4d5133f467ee567eb12))
* **deps:** update k8s.io/utils digest (be93311 → cf1189d) ([#371](https://github.com/home-operations/tuppr/issues/371)) ([15667e7](https://github.com/home-operations/tuppr/commit/15667e7ceb47d3f6fde54903efc5fcb9ffe38291))
* **deps:** update module github.com/google/cel-go (v0.29.1 → v0.29.2) ([#373](https://github.com/home-operations/tuppr/issues/373)) ([953a456](https://github.com/home-operations/tuppr/commit/953a456700d8556f731ea765294ea411d9bc1fde))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.13.5 → v1.13.6) ([#378](https://github.com/home-operations/tuppr/issues/378)) ([9b7f738](https://github.com/home-operations/tuppr/commit/9b7f7380e510ffa495b079f718ba24b207ddf65b))


### Miscellaneous Chores

* **mise:** Update tool go (1.26.4 → 1.26.5) ([#375](https://github.com/home-operations/tuppr/issues/375)) ([a3f45ce](https://github.com/home-operations/tuppr/commit/a3f45ce214939a9c013cbd29a646cad9695fdbcb))
* **mise:** Update tool helm (4.2.2 → 4.2.3) ([#380](https://github.com/home-operations/tuppr/issues/380)) ([bcd1f05](https://github.com/home-operations/tuppr/commit/bcd1f0519e8c5bf8c2dbe4daa3496834a33453fd))
* **mise:** Update tool lefthook (2.1.9 → 2.1.10) ([#374](https://github.com/home-operations/tuppr/issues/374)) ([c5ac0fa](https://github.com/home-operations/tuppr/commit/c5ac0fadef510ca52b7b6650ffb37f63423ba3e8))
* **mise:** Update tool opentofu (1.12.3 → 1.12.4) ([#381](https://github.com/home-operations/tuppr/issues/381)) ([b6ef532](https://github.com/home-operations/tuppr/commit/b6ef532dd38cb5974b727f97bd5061cb188a6907))
* **mise:** Update tool oxfmt (0.57.0 → 0.58.0) ([#370](https://github.com/home-operations/tuppr/issues/370)) ([dec826d](https://github.com/home-operations/tuppr/commit/dec826d22cc2d35bb3341c3a76518070fdc2bf32))
* **mise:** Update tool oxfmt (0.58.0 → 0.59.0) ([#382](https://github.com/home-operations/tuppr/issues/382)) ([94d3c0c](https://github.com/home-operations/tuppr/commit/94d3c0c814f6f6e979d159ce5d3a2d807bf272ef))
* **mise:** Update tool talosctl (1.13.5 → 1.13.6) ([#376](https://github.com/home-operations/tuppr/issues/376)) ([bceeead](https://github.com/home-operations/tuppr/commit/bceeead94032914236b58404678076b22fce315a))
* **mise:** Update tool zizmor (1.26.1 → 1.27.0) ([#383](https://github.com/home-operations/tuppr/issues/383)) ([fad0ccf](https://github.com/home-operations/tuppr/commit/fad0ccf7488bc422820917d1a22407a49bcec062))

## [0.3.0](https://github.com/home-operations/tuppr/compare/0.2.9...0.3.0) (2026-07-04)


### ⚠ BREAKING CHANGES

* single always-on operational port; drop metrics disable/secure options ([#369](https://github.com/home-operations/tuppr/issues/369))

### Features

* **deps:** update module github.com/google/cel-go (v0.28.1 → v0.29.1) ([#367](https://github.com/home-operations/tuppr/issues/367)) ([c7ae4bf](https://github.com/home-operations/tuppr/commit/c7ae4bf1ab73e9315ae2deac7978d19e048c47af))
* **deps:** update module google.golang.org/grpc (v1.81.1 → v1.82.0) ([#365](https://github.com/home-operations/tuppr/issues/365)) ([565bfd1](https://github.com/home-operations/tuppr/commit/565bfd118886d16b24277761a99d7176e724d780))
* single always-on operational port; drop metrics disable/secure options ([#369](https://github.com/home-operations/tuppr/issues/369)) ([6b13df8](https://github.com/home-operations/tuppr/commit/6b13df8f49ccbcfdb8cdff9b1965faefbbae99d1))


### Bug Fixes

* **deps:** update module github.com/cosi-project/runtime (v1.16.1 → v1.16.2) ([#366](https://github.com/home-operations/tuppr/issues/366)) ([b642c57](https://github.com/home-operations/tuppr/commit/b642c579de6fd77fb040e1e63149db194e65c156))

## [0.2.9](https://github.com/home-operations/tuppr/compare/0.2.8...0.2.9) (2026-06-30)


### Bug Fixes

* **talos:** gate --drain flag behind talosctl &gt;= 1.13 ([4d69b9f](https://github.com/home-operations/tuppr/commit/4d69b9ff6399135df77da92d187e046489f0fa42))


### Miscellaneous Chores

* **renovate:** inherit shared toolchain + chart-docs presets ([#361](https://github.com/home-operations/tuppr/issues/361)) ([35cb0dd](https://github.com/home-operations/tuppr/commit/35cb0dd19a4783506facc185d33d2c70a8c282be))

## [0.2.8](https://github.com/home-operations/tuppr/compare/0.2.7...0.2.8) (2026-06-28)


### Features

* add waitForVolumeDetach policy to wait for CSI detach before reboot ([#360](https://github.com/home-operations/tuppr/issues/360)) ([9b2e3cf](https://github.com/home-operations/tuppr/commit/9b2e3cf0a5ebe3bd939578364ba9fea216fd71ad))
* **container:** update image ghcr.io/siderolabs/installer (v1.11.0 → v1.13.4) ([#354](https://github.com/home-operations/tuppr/issues/354)) ([0fc9cb8](https://github.com/home-operations/tuppr/commit/0fc9cb80e59e5a7d5178072f14207c13564717a5))
* **container:** update image ghcr.io/siderolabs/kubelet (v1.34.0 → v1.36.2) ([#355](https://github.com/home-operations/tuppr/issues/355)) ([9118404](https://github.com/home-operations/tuppr/commit/91184049b72c15df3be2ce187221bff3aa176efa))
* **deps:** update module github.com/onsi/ginkgo/v2 (v2.30.0 → v2.32.0) ([#337](https://github.com/home-operations/tuppr/issues/337)) ([8269165](https://github.com/home-operations/tuppr/commit/8269165339d0e179f3d220303516fba77532c5fe))
* **deps:** update module github.com/onsi/gomega (v1.41.0 → v1.42.1) ([#338](https://github.com/home-operations/tuppr/issues/338)) ([8fa0fc1](https://github.com/home-operations/tuppr/commit/8fa0fc13203fe0e635cdd294d01f1af1ae10b867))
* serve metrics and health on a single 8081 port ([#349](https://github.com/home-operations/tuppr/issues/349)) ([29a2318](https://github.com/home-operations/tuppr/commit/29a231851551051dd5a423412ad3368d31e5f428))


### Bug Fixes

* **chart:** honor serviceAccount.automount=false ([#348](https://github.com/home-operations/tuppr/issues/348)) ([b81036f](https://github.com/home-operations/tuppr/commit/b81036f116d13c2290082521d3018adae5ed1ffa))
* **container:** update image ghcr.io/siderolabs/installer (v1.13.4 → v1.13.5) ([#357](https://github.com/home-operations/tuppr/issues/357)) ([b3aa84b](https://github.com/home-operations/tuppr/commit/b3aa84ba6f8f7956fc97d1bb82f0242f1526b6f4))
* **deps:** update k8s.io/utils digest (ff6756f → be93311) ([#344](https://github.com/home-operations/tuppr/issues/344)) ([fd927e5](https://github.com/home-operations/tuppr/commit/fd927e554e652ff4b99a700e434b81439653772e))
* **deps:** update kubernetes monorepo (v0.36.1 → v0.36.2) ([#333](https://github.com/home-operations/tuppr/issues/333)) ([85a94b2](https://github.com/home-operations/tuppr/commit/85a94b2d7e30af9e09e2bdfa96f80adcc49e834a))
* **deps:** update module github.com/google/go-containerregistry (v0.21.6 → v0.21.7) ([#346](https://github.com/home-operations/tuppr/issues/346)) ([bfffdfd](https://github.com/home-operations/tuppr/commit/bfffdfdf53f9c3fceed83a6b597c3503a4f978e0))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.13.3 → v1.13.5) ([#322](https://github.com/home-operations/tuppr/issues/322)) ([a0d97ff](https://github.com/home-operations/tuppr/commit/a0d97ff0c31ce01329519f65361227f9a38627f9))


### Miscellaneous Chores

* add minimumGroupSize to Go toolchain configuration ([528c432](https://github.com/home-operations/tuppr/commit/528c4325f2ad1ee3bb34bf75879f443130a82ef3))
* **mise:** Update tool hcloud (1.65.0 → 1.66.0) ([#359](https://github.com/home-operations/tuppr/issues/359)) ([bf64e9e](https://github.com/home-operations/tuppr/commit/bf64e9e96719c59c5847d201f778926d578a9a7b))
* **mise:** update tool helm (4.2.0 → 4.2.2) ([#331](https://github.com/home-operations/tuppr/issues/331)) ([bb0f62f](https://github.com/home-operations/tuppr/commit/bb0f62f970826cbd7aff721f5e11e42dc79b0173))
* **mise:** Update tool jq (1.8.1 → 1.8.2) ([#351](https://github.com/home-operations/tuppr/issues/351)) ([47e4780](https://github.com/home-operations/tuppr/commit/47e4780fcab9b4bfa8e2e044a3977e1c47b636e2))
* **mise:** update tool opentofu (1.12.1 → 1.12.2) ([#332](https://github.com/home-operations/tuppr/issues/332)) ([bf1e1ef](https://github.com/home-operations/tuppr/commit/bf1e1efdbe764bca40ed772b9c474e3a51971500))
* **mise:** Update tool opentofu (1.12.2 → 1.12.3) ([#350](https://github.com/home-operations/tuppr/issues/350)) ([777c933](https://github.com/home-operations/tuppr/commit/777c9335b596641a53980b2dddcc53050b51011e))
* **mise:** update tool oxfmt (0.54.0 → 0.55.0) ([#341](https://github.com/home-operations/tuppr/issues/341)) ([b300587](https://github.com/home-operations/tuppr/commit/b3005876829abd733e456a85e94d9e6c864d822d))
* **mise:** Update tool oxfmt (0.55.0 → 0.56.0) ([#353](https://github.com/home-operations/tuppr/issues/353)) ([b110e5a](https://github.com/home-operations/tuppr/commit/b110e5acd9d5ead9958975284d4df1fcde5bc04b))
* **mise:** Update tool talosctl (1.13.4 → 1.13.5) ([#356](https://github.com/home-operations/tuppr/issues/356)) ([2ec0f5d](https://github.com/home-operations/tuppr/commit/2ec0f5da4784101e787b27c315891f6f1d557283))
* **mise:** Update tool zizmor (1.25.2 → 1.26.1) ([#352](https://github.com/home-operations/tuppr/issues/352)) ([26a5190](https://github.com/home-operations/tuppr/commit/26a5190d7e86bdbc87c4ea16f4de7f20c6f48a40))
* remove devcontainer ([a8a9465](https://github.com/home-operations/tuppr/commit/a8a9465e8bf621ee5e2d7ab296b0706468cb65c1))

## [0.2.7](https://github.com/home-operations/tuppr/compare/0.2.6...0.2.7) (2026-06-17)


### Bug Fixes

* **controllers:** surface reconcile errors in TalosUpgrade/Kubernetes Upgrade status ([#342](https://github.com/home-operations/tuppr/issues/342)) ([02af953](https://github.com/home-operations/tuppr/commit/02af953616d3adde637fb91bb772be92a7e90a17))

## [0.2.6](https://github.com/home-operations/tuppr/compare/0.2.5...0.2.6) (2026-06-13)


### Bug Fixes

* **talos:** default placement to hard, degrade to preferred on single-node ([#335](https://github.com/home-operations/tuppr/issues/335)) ([5ab17c6](https://github.com/home-operations/tuppr/commit/5ab17c67e4af6feff7d5226ca7d6d4fe30204c37))

## [0.2.5](https://github.com/home-operations/tuppr/compare/0.2.4...0.2.5) (2026-06-12)


### Features

* **deps:** update module github.com/onsi/ginkgo/v2 (v2.29.0 → v2.30.0) ([#328](https://github.com/home-operations/tuppr/issues/328)) ([827a597](https://github.com/home-operations/tuppr/commit/827a597c4d12b8d7184d9062a97d1773f4f871c9))
* taint outdated nodes with PreferNoSchedule to reduce upgrade churn ([578a6a2](https://github.com/home-operations/tuppr/commit/578a6a2ce89287cc1a5a112ef048e4d314c32635))


### Miscellaneous Chores

* **mise:** update tool kubectl (1.36.1 → 1.36.2) ([#330](https://github.com/home-operations/tuppr/issues/330)) ([565c1e5](https://github.com/home-operations/tuppr/commit/565c1e52c78b26271881d058f43c8fef798d7b65))

## [0.2.4](https://github.com/home-operations/tuppr/compare/0.2.3...0.2.4) (2026-06-09)


### Features

* **github-release:** update release helm-unittest/helm-unittest (v1.0.3 → v1.1.1) ([#316](https://github.com/home-operations/tuppr/issues/316)) ([f98ea83](https://github.com/home-operations/tuppr/commit/f98ea8367ab799916e6a573dd833b2d6422ca616))
* **mise:** update tool cosign (3.0.6 → 3.1.1) ([#324](https://github.com/home-operations/tuppr/issues/324)) ([0d653c8](https://github.com/home-operations/tuppr/commit/0d653c822b636322d402704a5dbd7a4c7929e3d7))
* **mise:** update tool oxfmt (0.53.0 → 0.54.0) ([#319](https://github.com/home-operations/tuppr/issues/319)) ([10f63b5](https://github.com/home-operations/tuppr/commit/10f63b5f17fd0bdb764b4200be7df93d7f42c336))
* **talos:** Add NoDrain to talos policy ([#325](https://github.com/home-operations/tuppr/issues/325)) ([f4cb065](https://github.com/home-operations/tuppr/commit/f4cb0652158d11df0e7f0ff2b1c240112b087cbc))


### Bug Fixes

* **deps:** update module github.com/nicholas-fedor/shoutrrr (v0.16.0 → v0.16.1) ([#321](https://github.com/home-operations/tuppr/issues/321)) ([be87ceb](https://github.com/home-operations/tuppr/commit/be87cebb04fb4e5867adc643a358831555948802))

## [0.2.3](https://github.com/home-operations/tuppr/compare/0.2.2...0.2.3) (2026-06-07)


### Features

* **chart:** digest pinning, generated README + values schema, CI caching ([#312](https://github.com/home-operations/tuppr/issues/312)) ([65545b9](https://github.com/home-operations/tuppr/commit/65545b924b63b38b64abf89ccd730a1c70aa39cb))


### Bug Fixes

* **mise:** update go toolchain (1.26.2 → 1.26.4) ([#309](https://github.com/home-operations/tuppr/issues/309)) ([2491500](https://github.com/home-operations/tuppr/commit/249150072078bf3121c27ea57112902e07d7dd94))

## [0.2.2](https://github.com/home-operations/tuppr/compare/0.2.1...0.2.2) (2026-06-07)


### Features

* make controller upgrade first ([3b43bcf](https://github.com/home-operations/tuppr/commit/3b43bcfd0fb0e51c4b87cb6e1da4864ce219da7f))


### Miscellaneous Chores

* disable automerge for Go toolchain dependencies ([76555e7](https://github.com/home-operations/tuppr/commit/76555e7ce9a65986108d5e5da9f682e63e8c041e))
* update release-please-config.json to simplify paths ([6256955](https://github.com/home-operations/tuppr/commit/6256955f675c54a2f412079460fc987c47456121))

## [0.2.1](https://github.com/home-operations/tuppr/compare/0.2.0...0.2.1) (2026-06-05)


### Features

* **mise:** update tool hcloud (1.61.0 → 1.65.0) ([aabeb88](https://github.com/home-operations/tuppr/commit/aabeb8882253d88749c5abea83d44c8a5d0f9970))
* **mise:** update tool helm (4.1.1 → 4.2.0) ([3b12189](https://github.com/home-operations/tuppr/commit/3b12189df5b49e6fc3548bf2e48a8e93c82c4529))
* **mise:** update tool kubectl (1.35.1 → 1.36.1) ([0785dd4](https://github.com/home-operations/tuppr/commit/0785dd49d14d5ada05055db89176a9c4c96890a7))
* **mise:** update tool opentofu (1.11.4 → 1.12.1) ([0558ecb](https://github.com/home-operations/tuppr/commit/0558ecb7cdb294251c5dc921f2417bf76c1b2f26))
* **mise:** update tool stern (1.33.1 → 1.34.0) ([b0a9584](https://github.com/home-operations/tuppr/commit/b0a95842f8bab16d88527974bea2f2604b69c69f))
* **mise:** update tool talosctl (1.12.4 → 1.13.3) ([23d5fd8](https://github.com/home-operations/tuppr/commit/23d5fd80c528c34d516bfe0135fd96f434f2a525))


### Bug Fixes

* **talos:** disable talosctl drain on single-node upgrades ([#310](https://github.com/home-operations/tuppr/issues/310)) ([a82650e](https://github.com/home-operations/tuppr/commit/a82650e352af8565701b95eb29baa6b1dde57cfb))
* use mise as the single source of truth for go versions ([#307](https://github.com/home-operations/tuppr/issues/307)) ([f0ee83d](https://github.com/home-operations/tuppr/commit/f0ee83d7b4455281995689228d853f32bd47d10e))

## [0.2.0](https://github.com/home-operations/tuppr/compare/0.1.40...0.2.0) (2026-06-03)


### ⚠ BREAKING CHANGES

* **talos:** replace drain kubectl-safety fields with explicit enabled toggle

### Features

* **deps:** update module github.com/netresearch/go-cron (v0.14.0 → v0.15.0) ([#305](https://github.com/home-operations/tuppr/issues/305)) ([e3cfcc4](https://github.com/home-operations/tuppr/commit/e3cfcc4efdc596f03862d5f26804b45e89752ddc))
* **deps:** update module github.com/nicholas-fedor/shoutrrr (v0.14.3 → v0.15.1) ([#299](https://github.com/home-operations/tuppr/issues/299)) ([8ec342a](https://github.com/home-operations/tuppr/commit/8ec342a194c6b2aa6656d095d000ef9ceb22b63a))
* **deps:** update module github.com/nicholas-fedor/shoutrrr (v0.15.1 → v0.16.0) ([#306](https://github.com/home-operations/tuppr/issues/306)) ([23a9499](https://github.com/home-operations/tuppr/commit/23a9499727b384e9a1195dd0209277b053eace86))
* **mise:** update tool kind (0.31.0 → 0.32.0) ([7de70c0](https://github.com/home-operations/tuppr/commit/7de70c05f990f6cc9fdb64a805508ab940e0ffb2))
* **mise:** update tool oxfmt (0.52.0 → 0.53.0) ([cddeee2](https://github.com/home-operations/tuppr/commit/cddeee24522e1a9eb5c015b14d04998fc82f82d7))
* **talos:** replace drain kubectl-safety fields with explicit enabled toggle ([cfa6288](https://github.com/home-operations/tuppr/commit/cfa6288eb0ace91302a0993d6da72533b6f16388))


### Bug Fixes

* **mise:** update tool go (1.26.3 → 1.26.4) ([3e57408](https://github.com/home-operations/tuppr/commit/3e57408c85747f21114a2bccc4fb3770d754704e))


### Miscellaneous Chores

* move mise to mise folder ([85719a6](https://github.com/home-operations/tuppr/commit/85719a6590ac0e1e203d0d0bd06873f73ea6e59e))
* update mise lockfile ([7077075](https://github.com/home-operations/tuppr/commit/7077075377e0a66bbe5cd5598d3ef3001280e9a7))

## [0.1.40](https://github.com/home-operations/tuppr/compare/0.1.39...0.1.40) (2026-06-01)


### Bug Fixes

* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.13.2 → v1.13.3) ([#297](https://github.com/home-operations/tuppr/issues/297)) ([b9c581e](https://github.com/home-operations/tuppr/commit/b9c581e1d25a71a058e12c51ab7ca6f052d472a2))
* **mise:** update tool lefthook (2.1.8 → 2.1.9) ([7a8ef70](https://github.com/home-operations/tuppr/commit/7a8ef702783fcd381873fb45972654075c908c87))
* **talos:** dial control-plane IPs from controller client instead of talosconfig endpoint ([56536d8](https://github.com/home-operations/tuppr/commit/56536d875b1a598bc1688f546c82378f1946a1df))

## [0.1.39](https://github.com/home-operations/tuppr/compare/0.1.38...0.1.39) (2026-05-31)


### Bug Fixes

* **talos:** uncordon single-node clusters left cordoned by Talos's upgrade drain ([7d73d7d](https://github.com/home-operations/tuppr/commit/7d73d7dd10bcb6e03cfcb6e8585dab806cbdc13c))


### Miscellaneous Chores

* implement oxfmt ([20f917c](https://github.com/home-operations/tuppr/commit/20f917c50fb746dd9710d31ca53c30b903afc5a1))
* remove default draft-pull-request from release-please config ([21f7d53](https://github.com/home-operations/tuppr/commit/21f7d53e50ba4c04095debcbedd0780547375511))

## [0.1.38](https://github.com/home-operations/tuppr/compare/0.1.37...0.1.38) (2026-05-31)


### Bug Fixes

* **talos:** don't fail single-node upgrades when the reboot kills the upgrade pod ([2e57e79](https://github.com/home-operations/tuppr/commit/2e57e79d35fcfc392677a417841a9a8b3b6dc649))

## [0.1.37](https://github.com/home-operations/tuppr/compare/0.1.36...0.1.37) (2026-05-27)


### Features

* allow custom annotations and labels for prometheusRule ([c3371ed](https://github.com/home-operations/tuppr/commit/c3371ed5c30efb35d8b0b7e23aaf8bd557db91cc))

## [0.1.36](https://github.com/home-operations/tuppr/compare/0.1.35...0.1.36) (2026-05-22)


### Bug Fixes

* **deps:** update module github.com/cosi-project/runtime (v1.16.0 → v1.16.1) ([#291](https://github.com/home-operations/tuppr/issues/291)) ([c41028e](https://github.com/home-operations/tuppr/commit/c41028e013bca0d4d95263674d15b60fe40e2994))
* **deps:** update module github.com/google/go-containerregistry (v0.21.5 → v0.21.6) ([#289](https://github.com/home-operations/tuppr/issues/289)) ([be6e624](https://github.com/home-operations/tuppr/commit/be6e62476c81d2fea58d5edf45942fdb1fe3d2aa))
* **mise:** update tool aqua:evilmartians/lefthook (2.1.6 → 2.1.7) ([e448987](https://github.com/home-operations/tuppr/commit/e448987fd79fd2e30363d570e3d58e56a0faabc8))
* **mise:** update tool aqua:evilmartians/lefthook (2.1.7 → 2.1.8) ([35a344f](https://github.com/home-operations/tuppr/commit/35a344f7609f2816d3995e2e48cc527a53f0f3e0))


### Miscellaneous Chores

* add mise lockfile and update hooks ([21b77d3](https://github.com/home-operations/tuppr/commit/21b77d38a1868ed8a87482599a562a44ccd4dd6f))
* consolidation and standardization ([75f9603](https://github.com/home-operations/tuppr/commit/75f960371dd53826d5991f651d521f358849066c))
* drop strict lockfile mode to unblock Renovate ([82db2c9](https://github.com/home-operations/tuppr/commit/82db2c9c21ab3fc3dba3a84dbca1b0ab1b46448d))
* enable strict lockfile mode ([cc5c04d](https://github.com/home-operations/tuppr/commit/cc5c04d77613b150cbed178160351fd9ee2de906))
* extend lefthook from .github and split editorconfig ([e6bab2f](https://github.com/home-operations/tuppr/commit/e6bab2f91bf8aa8ecf16bddd6c10c001dc20b3b2))
* ignore devcontainers in release-please config ([c2621e0](https://github.com/home-operations/tuppr/commit/c2621e0be76cd3a66cb77fb26b90897c02100a16))
* ignore mise and github deps in release please ([1ad4553](https://github.com/home-operations/tuppr/commit/1ad45535b66403bccac7c03830a048464f1e3161))
* ignore self config in release-please config ([e11cfb6](https://github.com/home-operations/tuppr/commit/e11cfb666dd9d650b63916e9138d0553ee3eb987))
* migrate from makefile to mise ([#290](https://github.com/home-operations/tuppr/issues/290)) ([29fac8d](https://github.com/home-operations/tuppr/commit/29fac8d7ad39a00643e122b8bc44a80915a0c8d7))
* more standardizing ([ca2fd84](https://github.com/home-operations/tuppr/commit/ca2fd84e810ebb981bbaf0d165382f45738804e4))
* remove agent / claude file ([c3252e8](https://github.com/home-operations/tuppr/commit/c3252e88fd7150c3cff14dc3778ac59d2bfa7e49))
* shorten mise tool names and pin to semver ([94cbeae](https://github.com/home-operations/tuppr/commit/94cbeae2ffc4cf4367b589f0eacb6a84c3ae4dab))

## [0.1.35](https://github.com/home-operations/tuppr/compare/0.1.34...0.1.35) (2026-05-18)


### Features

* **deps:** update module github.com/onsi/ginkgo/v2 (v2.28.2 → v2.29.0) ([#285](https://github.com/home-operations/tuppr/issues/285)) ([bc3600b](https://github.com/home-operations/tuppr/commit/bc3600bc86a87b949a5845fab6a2bdb8cdec8c66))
* **deps:** update module github.com/onsi/gomega (v1.39.1 → v1.41.0) ([#286](https://github.com/home-operations/tuppr/issues/286)) ([4377294](https://github.com/home-operations/tuppr/commit/437729429c6f73b0c9ec47e4c7cd7fd814cd23eb))


### Code Refactoring

* set Ready condition on resource acceptance ([#283](https://github.com/home-operations/tuppr/issues/283)) ([5058c2c](https://github.com/home-operations/tuppr/commit/5058c2c56ea6e0a4dc80014e615c9c7dc8a71c50))

## [0.1.34](https://github.com/home-operations/tuppr/compare/0.1.33...0.1.34) (2026-05-16)


### Features

* expose maintenance Window Info ([63f4e4d](https://github.com/home-operations/tuppr/commit/63f4e4d9c74c7d37bcec211a08fbae3f2012d989))


### Bug Fixes

* **deps:** update module google.golang.org/grpc (v1.81.0 → v1.81.1) ([#279](https://github.com/home-operations/tuppr/issues/279)) ([3285689](https://github.com/home-operations/tuppr/commit/3285689c813d91e3556a7cc9299bf59293c674cb))
* **jobs:** error when multiple jobs share the same app label ([ae790dc](https://github.com/home-operations/tuppr/commit/ae790dcb6f8a1bebafe03a65f65183ce9386a24c))
* **kubernetesupgrade:** requeue instead of failing on transient verify errors ([43f04f1](https://github.com/home-operations/tuppr/commit/43f04f17da44bce785682bfa37f0326f9306bd2b))
* **kubernetesupgrade:** use shared label constants for job metadata ([8b748f8](https://github.com/home-operations/tuppr/commit/8b748f812f93b31d78d5506bbe1fcafcb287ccd7))
* **talos:** only retry transient errors in client ([0dcf6dd](https://github.com/home-operations/tuppr/commit/0dcf6dde99cf28cd65d2e22f19f25d4aaf92c89d))
* **talosupgrade:** honor per-node version annotation in verification ([248fd84](https://github.com/home-operations/tuppr/commit/248fd8482e981f97d9bcaa7a79fe5d17ea192d2c))
* **talosupgrade:** pick upgrade image from runtime extensions ([1c35fdd](https://github.com/home-operations/tuppr/commit/1c35fdd9e57f968b4e43817a6a86deeba0317f8a))
* **talosupgrade:** use IsAlreadyExists to detect job conflicts ([97633b8](https://github.com/home-operations/tuppr/commit/97633b86241d07763c204a046c95db795f1e40fe))
* **talosupgrade:** use named constant for postHookIndex status key ([3ddcc1e](https://github.com/home-operations/tuppr/commit/3ddcc1e187c202223c466995d410fed4f735c226))


### Code Refactoring

* **kubernetesupgrade:** cache discovery client across reconciles ([cb5df26](https://github.com/home-operations/tuppr/commit/cb5df2609f82f748b487a2924a1a6c078211cd70))
* **maintenance:** move 5m requeue cap into WindowResult.RequeueAfter ([c236a63](https://github.com/home-operations/tuppr/commit/c236a63d4bfebd57fc2b48efbdc2c1c6722d8cba))
* **upgradeaudit:** share status-patch helper across controllers ([355ab57](https://github.com/home-operations/tuppr/commit/355ab57806b160ef2403774bb5ade366571ec6b1))
* **upgradeaudit:** share timing-field sync between audit helpers ([cee251a](https://github.com/home-operations/tuppr/commit/cee251a0184c8fd3bab8f2e490aece5f7ffe22f7))

## [0.1.33](https://github.com/home-operations/tuppr/compare/0.1.32...0.1.33) (2026-05-15)


### Features

* **metrics:** expose per-node target version and active upgrade node ([f1ecb13](https://github.com/home-operations/tuppr/commit/f1ecb1327de7dc946140da0e733e75484eed8dce))

## [0.1.32](https://github.com/home-operations/tuppr/compare/0.1.31...0.1.32) (2026-05-14)


### Bug Fixes

* **talosupgrade:** pick a control-plane IP for --endpoints on workers ([84e822a](https://github.com/home-operations/tuppr/commit/84e822a85fb3b018555ee1e02ea8f118280a9918))
* **talosupgrade:** refuse generic installer reuse on managed platforms ([1e80a16](https://github.com/home-operations/tuppr/commit/1e80a164cb94da10f2f620b00634b0351dd1f434))
* **talosupgrade:** retry node label updates on conflict ([bf8ec45](https://github.com/home-operations/tuppr/commit/bf8ec45fa09e3d37c6d74d398807e221aa8c87a9))

## [0.1.31](https://github.com/home-operations/tuppr/compare/0.1.30...0.1.31) (2026-05-14)


### Features

* **healthcheck:** support label selectors ([#275](https://github.com/home-operations/tuppr/issues/275)) ([2860e05](https://github.com/home-operations/tuppr/commit/2860e05967521b6ef745fff47d9eca21d1d5a0a6))
* **mise:** update tool helm (4.1.4 → 4.2.0) ([096ca0e](https://github.com/home-operations/tuppr/commit/096ca0e98385057bfa4d3a55447b8673abe0e009))


### Miscellaneous Chores

* fix linter issue ([24bae4e](https://github.com/home-operations/tuppr/commit/24bae4ed3bf418e1637df782f3ef957993a5c34f))

## [0.1.30](https://github.com/home-operations/tuppr/compare/0.1.29...0.1.30) (2026-05-13)


### Bug Fixes

* run generate ([3cf7047](https://github.com/home-operations/tuppr/commit/3cf70479bcdf4933845bfafa03d69bfdb2dc8713))

## [0.1.29](https://github.com/home-operations/tuppr/compare/0.1.28...0.1.29) (2026-05-13)


### Bug Fixes

* **upgrade:** pin talosctl endpoints to IPs to survive CoreDNS drain ([eecc2e1](https://github.com/home-operations/tuppr/commit/eecc2e1f3f85a568f6e9fd4f90ab7fd4930acf79))


### Miscellaneous Chores

* fix metrics and cleanup dashboards ([3623587](https://github.com/home-operations/tuppr/commit/3623587aefc5825027b01afe23fc3e0889a428ad))

## [0.1.28](https://github.com/home-operations/tuppr/compare/0.1.27...0.1.28) (2026-05-13)


### Features

* **mise:** update tool aqua:operator-framework/operator-registry (1.67.0 → 1.68.0) ([756a584](https://github.com/home-operations/tuppr/commit/756a584ee3cd59a97dcac202f8f69e103cb62552))


### Bug Fixes

* **deps:** update kubernetes monorepo (v0.36.0 → v0.36.1) ([#271](https://github.com/home-operations/tuppr/issues/271)) ([329ccd4](https://github.com/home-operations/tuppr/commit/329ccd4da3b9fa95bd212291007f7db33a572390))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.13.0 → v1.13.2) ([#266](https://github.com/home-operations/tuppr/issues/266)) ([6691a96](https://github.com/home-operations/tuppr/commit/6691a96abb0a2b341ca7129fe787e26966689499))
* **deps:** update module sigs.k8s.io/controller-runtime (v0.24.0 → v0.24.1) ([#268](https://github.com/home-operations/tuppr/issues/268)) ([dfc5a96](https://github.com/home-operations/tuppr/commit/dfc5a96e042e3a54f572e90b798f3c5d85cd39dd))
* **kubernetesupgrade:** upgrade lagging worker that joins after completion ([841a9cf](https://github.com/home-operations/tuppr/commit/841a9cf1d60e9b72e869e5ec74cc07f842b028b8))
* make Failed terminal and cap completion-cycle thrash ([de8062e](https://github.com/home-operations/tuppr/commit/de8062e0964388ba98f0ad09bf9c7f296101ec27))
* **mise:** update tool setup-envtest (0.24.0 → 0.24.1) ([4dab561](https://github.com/home-operations/tuppr/commit/4dab5612df9b773739ec63d44cec4252e85f33fe))

## [0.1.27](https://github.com/home-operations/tuppr/compare/0.1.26...0.1.27) (2026-05-12)


### Features

* **deps:** update module github.com/cosi-project/runtime (v1.14.1 → v1.15.0) ([#261](https://github.com/home-operations/tuppr/issues/261)) ([519b1a6](https://github.com/home-operations/tuppr/commit/519b1a69c9e2eec02a3f7c5a9d9e41d9d5078fef))
* report upgrade progress via Conditions and stop phase flicker ([e40fbe1](https://github.com/home-operations/tuppr/commit/e40fbe16097af690d9fa8b42fcc965cd55176b70))


### Bug Fixes

* **deps:** update module github.com/cosi-project/runtime (v1.15.0 → v1.15.1) ([#265](https://github.com/home-operations/tuppr/issues/265)) ([ee084de](https://github.com/home-operations/tuppr/commit/ee084dec315fa7932bea02e200487172507d5264))

## [0.1.26](https://github.com/home-operations/tuppr/compare/0.1.25...0.1.26) (2026-05-08)


### Bug Fixes

* fix kubernetes endpoint selection ([418c244](https://github.com/home-operations/tuppr/commit/418c24423a10818f76549cea74e8e91de8addbe4))

## [0.1.25](https://github.com/home-operations/tuppr/compare/0.1.24...0.1.25) (2026-05-08)


### Bug Fixes

* **ci:** release helm job needs controller-gen from mise ([#260](https://github.com/home-operations/tuppr/issues/260)) ([678907a](https://github.com/home-operations/tuppr/commit/678907ac2cfbdd1e0d29b8173b65d771a89cb390))
* **mise:** update tool go (1.26.2 → 1.26.3) ([edf5088](https://github.com/home-operations/tuppr/commit/edf50882b282218c689097f81a1a48eab89a8541))
* remove capabilities gate for argocd ([f46bda4](https://github.com/home-operations/tuppr/commit/f46bda47b84c1fbac0de40b4b90c697234c980e5))


### Miscellaneous Chores

* **deps:** update k8s.io/utils digest (28399d8 → ff6756f) ([#259](https://github.com/home-operations/tuppr/issues/259)) ([7e6ff72](https://github.com/home-operations/tuppr/commit/7e6ff72c779f1e411e0e6af37d5608b5055367b0))

## [0.1.24](https://github.com/home-operations/tuppr/compare/0.1.23...0.1.24) (2026-05-07)


### ⚠ BREAKING CHANGES

* **github-action:** Update action googleapis/release-please-action (v4.4.1 → v5) ([#208](https://github.com/home-operations/tuppr/issues/208))
* **github-action:** Update action azure/setup-helm (v4.3.1 → v5.0.0) ([#191](https://github.com/home-operations/tuppr/issues/191))
* **github-action:** Update action actions/create-github-app-token (v2.2.2 → v3.0.0) ([#184](https://github.com/home-operations/tuppr/issues/184))
* **github-action:** Update action jdx/mise-action (v3.6.3 → v4.0.0) ([#183](https://github.com/home-operations/tuppr/issues/183))
* **github-action:** Update action docker/build-push-action (v6.19.2 → v7.0.0) ([#170](https://github.com/home-operations/tuppr/issues/170))
* **github-action:** Update action docker/metadata-action (v5.10.0 → v6.0.0) ([#169](https://github.com/home-operations/tuppr/issues/169))
* **github-action:** Update action docker/setup-buildx-action (v3.12.0 → v4.0.0) ([#166](https://github.com/home-operations/tuppr/issues/166))
* **github-action:** Update action docker/login-action (v3.7.0 → v4.0.0) ([#161](https://github.com/home-operations/tuppr/issues/161))
* **github-action:** Update GitHub Artifact Actions (major) ([#136](https://github.com/home-operations/tuppr/issues/136))
* **github-action:** Update GitHub Artifact Actions (major) ([#49](https://github.com/home-operations/tuppr/issues/49))
* **github-action:** Update action codex-/return-dispatch (v2.1.0 → v3.0.0) ([#44](https://github.com/home-operations/tuppr/issues/44))
* **github-action:** Update action actions/checkout (v5.0.1 → v6.0.0) ([#42](https://github.com/home-operations/tuppr/issues/42))
* **github-action:** Update action golangci/golangci-lint-action (v8.0.0 → v9.0.0) ([#38](https://github.com/home-operations/tuppr/issues/38))
* **github-action:** Update GitHub Artifact Actions (major) ([#30](https://github.com/home-operations/tuppr/issues/30))

### Features

* add annotation to force reset failed upgrade ([1f74d81](https://github.com/home-operations/tuppr/commit/1f74d81104e5626a452126f68e837e449cd29430))
* add basic contributing/issues/PR template ([954866e](https://github.com/home-operations/tuppr/commit/954866e6d2eff7c4ab5ca0803798526860fc21e0))
* add configurable talos upgrade timeout ([#61](https://github.com/home-operations/tuppr/issues/61)) ([21d98a2](https://github.com/home-operations/tuppr/commit/21d98a2eb455c8256a58ad104b29f54a5cd38d88))
* add grafanadashboard ([6a7aa77](https://github.com/home-operations/tuppr/commit/6a7aa77e56cf019412c7c6e765ab84a86def88ac))
* add maintenance window support ([#91](https://github.com/home-operations/tuppr/issues/91)) ([85484e9](https://github.com/home-operations/tuppr/commit/85484e9ff6d8aa2a5944593a98df7b9b78c0e537))
* add node labels during upgrades ([#110](https://github.com/home-operations/tuppr/issues/110)) ([f33dad8](https://github.com/home-operations/tuppr/commit/f33dad8b38a79e642427bcc80198a039cde77a3a))
* Add node selector for talosupgrade ([#103](https://github.com/home-operations/tuppr/issues/103)) ([d2b9a10](https://github.com/home-operations/tuppr/commit/d2b9a102f569b8b387479cfe10c1e11187c33dfd))
* add node watching for kubernetesupgrade ([b094963](https://github.com/home-operations/tuppr/commit/b094963fbc8be388be31822ab025c25560155891))
* add placementPreset to upgradePolicy ([707d90c](https://github.com/home-operations/tuppr/commit/707d90c6f92869602326db028608d90d189384b4))
* add stage support ([#48](https://github.com/home-operations/tuppr/issues/48)) ([e27e3f8](https://github.com/home-operations/tuppr/commit/e27e3f8ed5e2f563aa63ee0a536a680f48211c4d))
* add suspend annotation support ([70f1cdc](https://github.com/home-operations/tuppr/commit/70f1cdc826f690e93a9c5c7ab03aa6d4fe89ea46))
* add the build version ([5af75c8](https://github.com/home-operations/tuppr/commit/5af75c854c8e7c18164fde2c104773e70f53995e))
* Allow overriding talos schematic and version through node annotations ([#102](https://github.com/home-operations/tuppr/issues/102)) ([3c97b55](https://github.com/home-operations/tuppr/commit/3c97b55d0db2712f226273163a022a0d02ebbba9))
* block upgrades when talos version or schematic happen outside cr ([a202989](https://github.com/home-operations/tuppr/commit/a2029898d5fea9e234e42fe7b5ae63b2b5aa571d))
* check for drift in talosUpgrade or kubernetesUpgrade ([a74b856](https://github.com/home-operations/tuppr/commit/a74b856e36740df21f1e0480b5b984795499c950))
* Check image availability before creating a new job ([#100](https://github.com/home-operations/tuppr/issues/100)) ([fe7d85b](https://github.com/home-operations/tuppr/commit/fe7d85b4ef22092b3efe47a08dc839c5d363f6e4))
* clean up completed jobs after successful node upgrade ([689afa3](https://github.com/home-operations/tuppr/commit/689afa3d84100a92a2cecd7cb9e4cd3ae19719a9))
* configure drain behavior ([#112](https://github.com/home-operations/tuppr/issues/112)) ([d742f2c](https://github.com/home-operations/tuppr/commit/d742f2ceecabeae2b308d102c7763d30ac49073a))
* **container:** update image golang (1.24 → 1.25) ([#3](https://github.com/home-operations/tuppr/issues/3)) ([bd77005](https://github.com/home-operations/tuppr/commit/bd77005fc58350bdcff1b99cc551fc53fd011f03))
* **container:** update image golang (1.25 → 1.26) ([#84](https://github.com/home-operations/tuppr/issues/84)) ([9e740cf](https://github.com/home-operations/tuppr/commit/9e740cf74ae0c7f64864d2404db5decc85adf100))
* continue to evaluate healthchecks until all pass ([956e066](https://github.com/home-operations/tuppr/commit/956e066401e5b6a1c4f7d52fa005382e63b95976))
* **dashboards:** add hooks to dashboards ([53d3df2](https://github.com/home-operations/tuppr/commit/53d3df270a5a6407037b3560e8a2f3d230088bd0))
* **deps:** update kubernetes packages (v0.34.3 → v0.35.0) ([#53](https://github.com/home-operations/tuppr/issues/53)) ([0f99b0e](https://github.com/home-operations/tuppr/commit/0f99b0e71ef4c6394b1b7926986c91c67715d0aa))
* **deps:** update module github.com/cosi-project/runtime (v1.10.7 → v1.11.0) ([#15](https://github.com/home-operations/tuppr/issues/15)) ([9715b87](https://github.com/home-operations/tuppr/commit/9715b87d12548e2a07605f93b2ce3db66d2ffb60))
* **deps:** update module github.com/cosi-project/runtime (v1.11.0 → v1.12.0) ([#34](https://github.com/home-operations/tuppr/issues/34)) ([fc96fec](https://github.com/home-operations/tuppr/commit/fc96fecffa7b0e7686950651dc00842a8b68a9da))
* **deps:** update module github.com/cosi-project/runtime (v1.12.0 → v1.13.0) ([#43](https://github.com/home-operations/tuppr/issues/43)) ([1b05ecb](https://github.com/home-operations/tuppr/commit/1b05ecbf321fe584b1ad13e25874a150125113e7))
* **deps:** update module github.com/cosi-project/runtime (v1.13.0 → v1.14.0) ([#86](https://github.com/home-operations/tuppr/issues/86)) ([fa944c2](https://github.com/home-operations/tuppr/commit/fa944c2beb2bb2947bdebf1b10f8fcd8a7fad725))
* **deps:** update module github.com/google/cel-go (v0.26.1 → v0.27.0) ([#81](https://github.com/home-operations/tuppr/issues/81)) ([60ce746](https://github.com/home-operations/tuppr/commit/60ce746e074707e1f8299b8593ec94231b8b0d1b))
* **deps:** update module github.com/google/cel-go (v0.27.0 → v0.28.0) ([#199](https://github.com/home-operations/tuppr/issues/199)) ([1a6e8ad](https://github.com/home-operations/tuppr/commit/1a6e8adb38e21e68eef6225c7405e18c57aff6c1))
* **deps:** update module github.com/google/go-containerregistry (v0.20.7 → v0.21.0) ([#127](https://github.com/home-operations/tuppr/issues/127)) ([277c9df](https://github.com/home-operations/tuppr/commit/277c9dfa8555c180514227cc52815a242c02c02f))
* **deps:** update module github.com/netresearch/go-cron (v0.11.0 → v0.12.0) ([#123](https://github.com/home-operations/tuppr/issues/123)) ([6e972a3](https://github.com/home-operations/tuppr/commit/6e972a31b1bd4ec86fabb0a9c8cbf71427c7706a))
* **deps:** update module github.com/netresearch/go-cron (v0.12.0 → v0.13.0) ([#132](https://github.com/home-operations/tuppr/issues/132)) ([4ef4b53](https://github.com/home-operations/tuppr/commit/4ef4b53c30a80455bc327634d67465f43768abb2))
* **deps:** update module github.com/netresearch/go-cron (v0.13.4 → v0.14.0) ([#205](https://github.com/home-operations/tuppr/issues/205)) ([2076109](https://github.com/home-operations/tuppr/commit/2076109f39aa74a6bbabba13c195db7dfe9c01a6))
* **deps:** update module github.com/onsi/ginkgo/v2 (v2.25.3 → v2.26.0) ([#20](https://github.com/home-operations/tuppr/issues/20)) ([e33a4e1](https://github.com/home-operations/tuppr/commit/e33a4e107f3e214bf3f5fe86773c8cd8de1884ae))
* **deps:** update module github.com/onsi/ginkgo/v2 (v2.26.0 → v2.27.1) ([#29](https://github.com/home-operations/tuppr/issues/29)) ([723bbe8](https://github.com/home-operations/tuppr/commit/723bbe8e4606b426a68bcf2f8b0e809ea8917ded))
* **deps:** update module github.com/onsi/gomega (v1.36.1 → v1.38.2) ([#6](https://github.com/home-operations/tuppr/issues/6)) ([7382abf](https://github.com/home-operations/tuppr/commit/7382abfaf2d75e52568f9f63ce229e3e1e93c89d))
* **deps:** update module github.com/onsi/gomega (v1.38.3 → v1.39.0) ([#70](https://github.com/home-operations/tuppr/issues/70)) ([17ccf2f](https://github.com/home-operations/tuppr/commit/17ccf2f8a246e73938168bdd54a66ca87c712467))
* **deps:** update module github.com/open-policy-agent/cert-controller (v0.15.0 → v0.16.0) ([#181](https://github.com/home-operations/tuppr/issues/181)) ([2ddddd7](https://github.com/home-operations/tuppr/commit/2ddddd7141bae1cd2459be1710a8f01e788838a3))
* **deps:** update module github.com/prometheus/client_golang (v1.22.0 → v1.23.2) ([#24](https://github.com/home-operations/tuppr/issues/24)) ([3f92913](https://github.com/home-operations/tuppr/commit/3f92913845b7b7f512b491220dfa6fc19923fd7c))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.11.6 → v1.12.0) ([#58](https://github.com/home-operations/tuppr/issues/58)) ([aedf0f1](https://github.com/home-operations/tuppr/commit/aedf0f15ba6c9ab8e7cb99a5388ca73c2b8307de))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.12.7 → v1.13.0) ([#221](https://github.com/home-operations/tuppr/issues/221)) ([c5ed040](https://github.com/home-operations/tuppr/commit/c5ed040744fcb7bbf257852a11124b4ca090a096))
* **deps:** update module google.golang.org/grpc (v1.78.0 → v1.79.1) ([#124](https://github.com/home-operations/tuppr/issues/124)) ([d763f93](https://github.com/home-operations/tuppr/commit/d763f933aa7fe3a8a4eea1f1954fa098b9aef4ce))
* **deps:** update module google.golang.org/grpc (v1.79.3 → v1.80.0) ([#193](https://github.com/home-operations/tuppr/issues/193)) ([53c6c11](https://github.com/home-operations/tuppr/commit/53c6c118c7ccc7c8d7f7399769da39c7e7111926))
* **deps:** update module google.golang.org/grpc (v1.80.0 → v1.81.0) ([#236](https://github.com/home-operations/tuppr/issues/236)) ([fe5a77a](https://github.com/home-operations/tuppr/commit/fe5a77a2ea9f8294f375070a3778fcca140d88ad))
* **deps:** update module sigs.k8s.io/controller-runtime (v0.21.0 → v0.22.1) ([c0dfb7a](https://github.com/home-operations/tuppr/commit/c0dfb7a408d9352345003b85b28bd921aa1a72e9))
* **deps:** update module sigs.k8s.io/controller-runtime (v0.22.4 → v0.23.1) ([#76](https://github.com/home-operations/tuppr/issues/76)) ([98100d9](https://github.com/home-operations/tuppr/commit/98100d91ac7154b068f1d0f69ec18b36b83652d9))
* **deps:** update module sigs.k8s.io/controller-runtime (v0.23.3 → v0.24.0) ([#231](https://github.com/home-operations/tuppr/issues/231)) ([e20eed8](https://github.com/home-operations/tuppr/commit/e20eed85f53126a4c2f818f0dc3dddec209ecba6))
* e2e tests on hetzner cloud ([#125](https://github.com/home-operations/tuppr/issues/125)) ([93ba48f](https://github.com/home-operations/tuppr/commit/93ba48fcbd2377981bbf731ebfdaaffa3c4646e8))
* first pass at support prometheus metrics ([2088dad](https://github.com/home-operations/tuppr/commit/2088dad470694d872a6d29274490a0fd31a5c27e))
* gha workflow for Hetzner e2e tests ([#126](https://github.com/home-operations/tuppr/issues/126)) ([47d25e5](https://github.com/home-operations/tuppr/commit/47d25e5e2d19029ff4c536e25d6d7c14842733b4))
* **helm:** always create talos sa, pass talosconfig as volume to the controller, update rbac ([db30dc6](https://github.com/home-operations/tuppr/commit/db30dc6512dcaaf6bdcebedff12a894fbf6133bc))
* implement log level and update existing log messages ([#121](https://github.com/home-operations/tuppr/issues/121)) ([db2ed49](https://github.com/home-operations/tuppr/commit/db2ed49042c8bcd59a3390b3e871b535feebccd3))
* improve metrics ([9c729e3](https://github.com/home-operations/tuppr/commit/9c729e3087eb4dc23f9591de7b27e9de1e666967))
* improve metrics and grafanadashboard ([8138d9d](https://github.com/home-operations/tuppr/commit/8138d9d9aa0bf68c22895d9398fc6f2ae725f10d))
* improve talos upgrade alerting rules ([f9ff3a0](https://github.com/home-operations/tuppr/commit/f9ff3a014b9cc64f2ed0dcece757d62b194cbdb9))
* initial support for KubernetesUpgrade ([a8718ce](https://github.com/home-operations/tuppr/commit/a8718ce14b48251bcc0efa4da8abcaa85bf6488f))
* **internal,controller,kubernetesupgrade,talosupgradae:** set job la… ([#62](https://github.com/home-operations/tuppr/issues/62)) ([121ef08](https://github.com/home-operations/tuppr/commit/121ef082e8b7ce90f956e256b7d4a35ada24bf16))
* **kubernetesupgrade:** allow private registry for component images via spec.kubernetes.imageRepository ([824b5f8](https://github.com/home-operations/tuppr/commit/824b5f8b586a3cb70845c5f74d23076fcfb3cfa6))
* **kubernetesupgrade:** removes superflous version ([#250](https://github.com/home-operations/tuppr/issues/250)) ([15a3cae](https://github.com/home-operations/tuppr/commit/15a3cae41849ef5bef27e58cff22a77ce1671e7d))
* **mise:** update tool aqua:operator-framework/operator-registry (1.55.0 → 1.67.0) ([4a4d0f7](https://github.com/home-operations/tuppr/commit/4a4d0f79cd239cf6d356259a6e5ab02fdff3f0e0))
* **mise:** update tool go (1.25.7 → 1.26.0) ([5c137e6](https://github.com/home-operations/tuppr/commit/5c137e6d2687d4fb0c8240f3ea2e5519d9436cad))
* **mise:** update tool kube-controller-tools (v0.18.0 → v0.21.0) ([840804e](https://github.com/home-operations/tuppr/commit/840804ee2934d5eb6b948d34b366fa7509b79512))
* **mise:** update tool kustomize (5.6.0 → 5.8.1) ([bde43a4](https://github.com/home-operations/tuppr/commit/bde43a4ea752507c37a721a275265e81b2b3c259))
* **mise:** update tool operator-sdk (1.41.1 → 1.42.2) ([e9ac13c](https://github.com/home-operations/tuppr/commit/e9ac13c3b44562034e0b8ce1f53c1ffad8645968))
* **monitoring:** add prometheus rule to helm charts to alert failed upgrade ([#163](https://github.com/home-operations/tuppr/issues/163)) ([c9d0a69](https://github.com/home-operations/tuppr/commit/c9d0a69da151de2457657bf7ca6ec8c5b53d8683))
* record update history ([16d064b](https://github.com/home-operations/tuppr/commit/16d064b24da780b9c05a8d46009bc772c623f87f))
* **release:** use release-please ([#143](https://github.com/home-operations/tuppr/issues/143)) ([cf902cb](https://github.com/home-operations/tuppr/commit/cf902cbecadb7efc5ed820b8fb8cef5e7db40d9a))
* run healthchecks concurrently ([27c889b](https://github.com/home-operations/tuppr/commit/27c889b8896664268a00070fcf1f107a510f6764))
* **talos:** sync machine.install.image in stored config after upgrade ([b3eef0a](https://github.com/home-operations/tuppr/commit/b3eef0a9d9441276c5fa82f31bbff49c327e8d7d))
* **talosupgrade:** add parallelism support for concurrent node upgrades ([#201](https://github.com/home-operations/tuppr/issues/201)) ([c1c87ff](https://github.com/home-operations/tuppr/commit/c1c87ffa60f548dd2b2f514a6fb3a979749b5da1))
* **talosupgrade:** allow per-node factory URL override via tuppr.home-operations.com/factory-url annotation ([a150806](https://github.com/home-operations/tuppr/commit/a1508063e9454a6aadc1d93c44a89e3e3ae9f3c0))
* **talosupgrade:** auto-detect schematic from ([be13b9a](https://github.com/home-operations/tuppr/commit/be13b9af1b9fe4e1b5b87efbde44bb3bfa61e749))
* **talosupgrade:** pre/post-upgrade hooks via spec.hooks ([13a4364](https://github.com/home-operations/tuppr/commit/13a4364a919225275f3c99967c8364118fd9a372))
* **talosupgrade:** preserve any registry's install image across upgrades ([05b5fd7](https://github.com/home-operations/tuppr/commit/05b5fd70f0a995c9bb413f9210c16e869afed461))
* try to prevent talos and kube upgrades running at the same time ([6c9bb34](https://github.com/home-operations/tuppr/commit/6c9bb3411ea5abea5d6079dd99ec353a6c3e3044))
* use self-signed cert to remove cert-manager deps ([#92](https://github.com/home-operations/tuppr/issues/92)) ([386b86a](https://github.com/home-operations/tuppr/commit/386b86a4e553f9f454f06c1071939394b19fa4c0))
* watch nodes instead ([003e8d8](https://github.com/home-operations/tuppr/commit/003e8d818e8fab2975d61bd6442b95f004e625af))


### Bug Fixes

* (hopefully) stop e2e test dns flakes ([#144](https://github.com/home-operations/tuppr/issues/144)) ([5c69afa](https://github.com/home-operations/tuppr/commit/5c69afa7694237c26a50db5eac690f7d76906ada))
* add healthchecking phase ([#117](https://github.com/home-operations/tuppr/issues/117)) ([05b89d1](https://github.com/home-operations/tuppr/commit/05b89d165e5b764d9d19913a182306ca069548fa))
* add missing controller-gen ([11f982d](https://github.com/home-operations/tuppr/commit/11f982daa1065bac086e1a4fcf82ec9df86003ba))
* add missing reporter ([ca1a302](https://github.com/home-operations/tuppr/commit/ca1a3024d7838ff53b71a8578780895da45519c1))
* add retry logic to handle certificate regeneration during upgrades ([1d28067](https://github.com/home-operations/tuppr/commit/1d28067283508872dacbce132f4ba964264462cf))
* allow repo without tags but not the other way around ([#97](https://github.com/home-operations/tuppr/issues/97)) ([32199f8](https://github.com/home-operations/tuppr/commit/32199f839db4c112a1c3d2326444e1672333c959))
* assign args with equals for consistency ([1c1cbef](https://github.com/home-operations/tuppr/commit/1c1cbef9f43e3410b2705a229882e21b17ddead0))
* cel not find the status field ([f857d49](https://github.com/home-operations/tuppr/commit/f857d49ba423c82425815fe2a7d0228f06dfd4e4))
* **ci:** fix helm lint and pin version ([6257a83](https://github.com/home-operations/tuppr/commit/6257a83a5f9d5a3298524e2990e99cc37200e263))
* consistency in rbac ([69cb766](https://github.com/home-operations/tuppr/commit/69cb76642eade36ce4b891adb42db4e67adf428a))
* **controller:** reset observedGeneration on job failure to allow retry ([#178](https://github.com/home-operations/tuppr/issues/178)) ([182bb70](https://github.com/home-operations/tuppr/commit/182bb7002cf20fc9ac54ae0488b58efbb96edcaf))
* correct helm template for dashboard ([5e186de](https://github.com/home-operations/tuppr/commit/5e186de8821c91d9c190a8ddbed08791b7b52068))
* correct indent of templates ([e6e1dd0](https://github.com/home-operations/tuppr/commit/e6e1dd014fe33679aef7b1c994847f3bfcb578b9))
* correctly handle cert creation ([#95](https://github.com/home-operations/tuppr/issues/95)) ([38ce45f](https://github.com/home-operations/tuppr/commit/38ce45f68926798b28a2b9a644d11fac04723b2e))
* **crds:** remove duplicated enum for kubernetes upgrade job phase ([#141](https://github.com/home-operations/tuppr/issues/141)) ([43de0e0](https://github.com/home-operations/tuppr/commit/43de0e00c826c8ba299441f90d39b7015fe82db8))
* **crds:** remove duplicated validation policy for job phase ([#140](https://github.com/home-operations/tuppr/issues/140)) ([9549fce](https://github.com/home-operations/tuppr/commit/9549fce6cd3cd6d6251c436a573884d8b8e2cdc7))
* crufty old name ([df9c635](https://github.com/home-operations/tuppr/commit/df9c635d64cb0520e8111f456fe9348ed638d505))
* delete failed jobs and record out-of-band upgraded nodes ([b181950](https://github.com/home-operations/tuppr/commit/b181950083ab4514b3e1e8735280a72aaacb222c))
* **deps:** update kubernetes monorepo (v0.35.3 → v0.35.4) ([#203](https://github.com/home-operations/tuppr/issues/203)) ([e7b6e76](https://github.com/home-operations/tuppr/commit/e7b6e765fef6746a19fbf1f4f2c07dce442b69cb))
* **deps:** update kubernetes packages (v0.34.0 → v0.34.1) ([#4](https://github.com/home-operations/tuppr/issues/4)) ([65c29ab](https://github.com/home-operations/tuppr/commit/65c29ab4ae0bacf61139097fcec5a111f666cfa2))
* **deps:** update kubernetes packages (v0.34.1 → v0.34.2) ([#41](https://github.com/home-operations/tuppr/issues/41)) ([0aacc92](https://github.com/home-operations/tuppr/commit/0aacc922ff03182659126d8c3118b3aa160edcc1))
* **deps:** update kubernetes packages (v0.34.2 → v0.34.3) ([#47](https://github.com/home-operations/tuppr/issues/47)) ([4ee5eb8](https://github.com/home-operations/tuppr/commit/4ee5eb841c15c908ee05c7febd13cf2209eb86b9))
* **deps:** update kubernetes packages (v0.35.0 → v0.35.1) ([#85](https://github.com/home-operations/tuppr/issues/85)) ([dba666f](https://github.com/home-operations/tuppr/commit/dba666f15cb76bf4a255630a7e0333dc9f684329))
* **deps:** update kubernetes packages (v0.35.1 → v0.35.2) ([#137](https://github.com/home-operations/tuppr/issues/137)) ([d7f6d5d](https://github.com/home-operations/tuppr/commit/d7f6d5ddd18fbc41a349529eab788f928609dc48))
* **deps:** update kubernetes packages (v0.35.2 → v0.35.3) ([#187](https://github.com/home-operations/tuppr/issues/187)) ([e8cee02](https://github.com/home-operations/tuppr/commit/e8cee027c3480be2d7196067b4969bb32f539d60))
* **deps:** update module github.com/cosi-project/runtime (v1.14.0 → v1.14.1) ([#192](https://github.com/home-operations/tuppr/issues/192)) ([8932a43](https://github.com/home-operations/tuppr/commit/8932a43dd90e328f4cec353d2b7adcd520b3c3c5))
* **deps:** update module github.com/google/cel-go (v0.26.0 → v0.26.1) ([#11](https://github.com/home-operations/tuppr/issues/11)) ([18c63f7](https://github.com/home-operations/tuppr/commit/18c63f7f4e8138f70732167e9294c54964429972))
* **deps:** update module github.com/google/go-containerregistry (v0.21.0 → v0.21.1) ([#134](https://github.com/home-operations/tuppr/issues/134)) ([4727816](https://github.com/home-operations/tuppr/commit/4727816477c5145c29305d5028fe99dac1be7dd6))
* **deps:** update module github.com/google/go-containerregistry (v0.21.1 → v0.21.2) ([#153](https://github.com/home-operations/tuppr/issues/153)) ([5389555](https://github.com/home-operations/tuppr/commit/5389555d75da479ff08ed8314f8b8b1e72bfd05b))
* **deps:** update module github.com/google/go-containerregistry (v0.21.2 → v0.21.3) ([#185](https://github.com/home-operations/tuppr/issues/185)) ([a89f927](https://github.com/home-operations/tuppr/commit/a89f927dbf372f86f660639f1e2cc95835f05d97))
* **deps:** update module github.com/google/go-containerregistry (v0.21.3 → v0.21.4) ([#198](https://github.com/home-operations/tuppr/issues/198)) ([58d55f7](https://github.com/home-operations/tuppr/commit/58d55f7ac19d07379f0b5899459edefbcfafa050))
* **deps:** update module github.com/google/go-containerregistry (v0.21.4 → v0.21.5) ([#202](https://github.com/home-operations/tuppr/issues/202)) ([411bd35](https://github.com/home-operations/tuppr/commit/411bd35f45f9fc445c246c845c8d1f275595d7b8))
* **deps:** update module github.com/netresearch/go-cron (v0.13.0 → v0.13.1) ([#173](https://github.com/home-operations/tuppr/issues/173)) ([0f4a9ab](https://github.com/home-operations/tuppr/commit/0f4a9ab956a5ba62a6c9d3ca305f8e6ca00ab28d))
* **deps:** update module github.com/netresearch/go-cron (v0.13.1 → v0.13.4) ([#196](https://github.com/home-operations/tuppr/issues/196)) ([f3cc15b](https://github.com/home-operations/tuppr/commit/f3cc15b243af9aa31b7cd317815e6e14c746defb))
* **deps:** update module github.com/onsi/ginkgo/v2 (v2.25.1 → v2.25.3) ([#5](https://github.com/home-operations/tuppr/issues/5)) ([4a20420](https://github.com/home-operations/tuppr/commit/4a20420d937b45008af950ecc6b997d0ec02464d))
* **deps:** update module github.com/onsi/ginkgo/v2 (v2.27.1 → v2.27.2) ([#31](https://github.com/home-operations/tuppr/issues/31)) ([69064bd](https://github.com/home-operations/tuppr/commit/69064bd9641b50f6559833c5c7559e01a42da1ef))
* **deps:** update module github.com/onsi/ginkgo/v2 (v2.27.2 → v2.27.3) ([#45](https://github.com/home-operations/tuppr/issues/45)) ([c6d9e78](https://github.com/home-operations/tuppr/commit/c6d9e789e220d70356227481eb8770a5121370b1))
* **deps:** update module github.com/onsi/ginkgo/v2 (v2.27.3 → v2.27.4) ([#69](https://github.com/home-operations/tuppr/issues/69)) ([68f4bf3](https://github.com/home-operations/tuppr/commit/68f4bf381269614565e7d7c26adef1ab475a7998))
* **deps:** update module github.com/onsi/ginkgo/v2 (v2.27.4 → v2.27.5) ([#74](https://github.com/home-operations/tuppr/issues/74)) ([d511b0b](https://github.com/home-operations/tuppr/commit/d511b0b030361cbea32ebc072c63ebc99cd56bb8))
* **deps:** update module github.com/onsi/ginkgo/v2 (v2.28.0 → v2.28.1) ([#82](https://github.com/home-operations/tuppr/issues/82)) ([8123542](https://github.com/home-operations/tuppr/commit/812354297650bb6c1733fdec12921d54cb2d7009))
* **deps:** update module github.com/onsi/ginkgo/v2 (v2.28.1 → v2.28.2) ([#217](https://github.com/home-operations/tuppr/issues/217)) ([b73d974](https://github.com/home-operations/tuppr/commit/b73d974800ffc02ac504f1a4a8c5d12a60a5fc3d))
* **deps:** update module github.com/onsi/gomega (v1.38.2 → v1.38.3) ([#46](https://github.com/home-operations/tuppr/issues/46)) ([4fcfeae](https://github.com/home-operations/tuppr/commit/4fcfeae03113d47a2c4e6eebe5c4d0b824f7ab62))
* **deps:** update module github.com/onsi/gomega (v1.39.0 → v1.39.1) ([#80](https://github.com/home-operations/tuppr/issues/80)) ([942bc3a](https://github.com/home-operations/tuppr/commit/942bc3acf61ef77ffd9e1d9893925c73e52d0bd9))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.11.1 → v1.11.2) ([#19](https://github.com/home-operations/tuppr/issues/19)) ([e8136a0](https://github.com/home-operations/tuppr/commit/e8136a0587435bb5d13abc20c703ef614a87532f))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.11.2 → v1.11.3) ([#26](https://github.com/home-operations/tuppr/issues/26)) ([e4ed948](https://github.com/home-operations/tuppr/commit/e4ed9483fdfe35c56846afe2093ce241a45e7926))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.11.3 → v1.11.4) ([#35](https://github.com/home-operations/tuppr/issues/35)) ([6dd249c](https://github.com/home-operations/tuppr/commit/6dd249c94d3eeffa08ced9051a33f3068218432d))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.11.4 → v1.11.5) ([#36](https://github.com/home-operations/tuppr/issues/36)) ([c3601a9](https://github.com/home-operations/tuppr/commit/c3601a9c6dcc5d386aca2a004de87e38990f0b91))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.11.5 → v1.11.6) ([#52](https://github.com/home-operations/tuppr/issues/52)) ([dd19198](https://github.com/home-operations/tuppr/commit/dd19198e4ce4d95d9c3e46da7f0e021c4f77bf54))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.12.0 → v1.12.1) ([#64](https://github.com/home-operations/tuppr/issues/64)) ([ab72217](https://github.com/home-operations/tuppr/commit/ab722179aa0ef70f9eafcf0aba18564483ce8e00))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.12.1 → v1.12.3) ([#77](https://github.com/home-operations/tuppr/issues/77)) ([62f738d](https://github.com/home-operations/tuppr/commit/62f738d26691420ef3ca2961feaf07aafd711407))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.12.3 → v1.12.4) ([#87](https://github.com/home-operations/tuppr/issues/87)) ([714f2da](https://github.com/home-operations/tuppr/commit/714f2da45d8f64286501604e53948e4ca8b843ff))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.12.4 → v1.12.5) ([#174](https://github.com/home-operations/tuppr/issues/174)) ([e693896](https://github.com/home-operations/tuppr/commit/e693896abe47891a6ac4f8ff86d959a35e2524d0))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.12.5 → v1.12.6) ([#188](https://github.com/home-operations/tuppr/issues/188)) ([60a301c](https://github.com/home-operations/tuppr/commit/60a301c2db25ab6552fc2dae0bd17db24429cf98))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.12.6 → v1.12.7) ([#212](https://github.com/home-operations/tuppr/issues/212)) ([9656f16](https://github.com/home-operations/tuppr/commit/9656f16680691eda7c0c06a666fb479d71c11046))
* **deps:** update module google.golang.org/grpc (v1.79.1 → v1.79.2) ([#171](https://github.com/home-operations/tuppr/issues/171)) ([35a4af8](https://github.com/home-operations/tuppr/commit/35a4af8611008a57efccbb77bc4bf68defbf7ae1))
* **deps:** update module google.golang.org/grpc (v1.79.2 → v1.79.3) ([#186](https://github.com/home-operations/tuppr/issues/186)) ([21406a0](https://github.com/home-operations/tuppr/commit/21406a03c94b82320fdd2e2062f88bda26c7a15f))
* **deps:** update module sigs.k8s.io/controller-runtime (v0.22.1 → v0.22.2) ([#23](https://github.com/home-operations/tuppr/issues/23)) ([4dcc78b](https://github.com/home-operations/tuppr/commit/4dcc78bbef340cf24c7038cf3df479ec3884fd3d))
* **deps:** update module sigs.k8s.io/controller-runtime (v0.22.2 → v0.22.3) ([#25](https://github.com/home-operations/tuppr/issues/25)) ([879b22b](https://github.com/home-operations/tuppr/commit/879b22b0f5565cb4f654f52d58eb905b42effbd6))
* **deps:** update module sigs.k8s.io/controller-runtime (v0.22.3 → v0.22.4) ([#33](https://github.com/home-operations/tuppr/issues/33)) ([2fdd4d1](https://github.com/home-operations/tuppr/commit/2fdd4d110a52b34e2109d109f24bcb84ea069f19))
* **deps:** update module sigs.k8s.io/controller-runtime (v0.23.1 → v0.23.2) ([#167](https://github.com/home-operations/tuppr/issues/167)) ([395dd7c](https://github.com/home-operations/tuppr/commit/395dd7ca854ab50092a4bdade402f10edb94d6f6))
* **deps:** update module sigs.k8s.io/controller-runtime (v0.23.2 → v0.23.3) ([#168](https://github.com/home-operations/tuppr/issues/168)) ([15a8a60](https://github.com/home-operations/tuppr/commit/15a8a60f13ef1fae7c628020dabe2dba5adf5196))
* disable secure metrics by default ([7a40fa5](https://github.com/home-operations/tuppr/commit/7a40fa5e23eb8e6886b28528fe26699028047af9))
* ensure pod is deleted when job is deleted ([92f2312](https://github.com/home-operations/tuppr/commit/92f23121bcd784f337c37d314569056fedd0dfec))
* error on talosctl version detection failure instead of falling back to latest ([#130](https://github.com/home-operations/tuppr/issues/130)) ([277a836](https://github.com/home-operations/tuppr/commit/277a8360299617ba49d4e4657151e426daa2b9c0))
* fix lint and tests ([249acd9](https://github.com/home-operations/tuppr/commit/249acd9ff5128b1ddffa6ea59c9353e7a29eb04b))
* forgot to save file ([6be4cfc](https://github.com/home-operations/tuppr/commit/6be4cfc35b8ef6fcb581452cb97603b2a6d4b3db))
* getTalosVersion func ([c5a7372](https://github.com/home-operations/tuppr/commit/c5a73720ace16d365268933438756233160f2aa9))
* handle correctly maintenance window when not all node are updated ([#148](https://github.com/home-operations/tuppr/issues/148)) ([0c7a735](https://github.com/home-operations/tuppr/commit/0c7a735d4795eb7e07036b042127a59587ba85ee))
* handle missing cert during startup ([#93](https://github.com/home-operations/tuppr/issues/93)) ([ea6eb3b](https://github.com/home-operations/tuppr/commit/ea6eb3bdedfe9b39feb25216a48c4f79348e2058))
* handling of which talosctl image to use ([53aea04](https://github.com/home-operations/tuppr/commit/53aea049f46c96767e090b2f4a74dc0f7661230f))
* harden e2e-test resources cleanup ([#131](https://github.com/home-operations/tuppr/issues/131)) ([ad04a99](https://github.com/home-operations/tuppr/commit/ad04a999461a980b52c00934a7c26ff16bf64f4e))
* **helm:** add missing brackets in prometheus rule template ([#177](https://github.com/home-operations/tuppr/issues/177)) ([7c56d14](https://github.com/home-operations/tuppr/commit/7c56d14af897cf70bbe92464a814643e550e9c3e))
* improve phases ([#115](https://github.com/home-operations/tuppr/issues/115)) ([234399f](https://github.com/home-operations/tuppr/commit/234399fbfd3165b062ce1ed7d7fe5e53e96c51d2))
* increase affinity weights and decrease resource requests ([ff1eda0](https://github.com/home-operations/tuppr/commit/ff1eda038e3d11454982c88c03a9ca1581db05c7))
* it is placement not placementPreset ([7c6161a](https://github.com/home-operations/tuppr/commit/7c6161ab7de6a2791b5fb77d82dc8b3a1fb42ead))
* **k8s-upgrade:** reprocess partial update ([#109](https://github.com/home-operations/tuppr/issues/109)) ([99cbe9e](https://github.com/home-operations/tuppr/commit/99cbe9ec4dde0fe5c99afbe2a6d2b14e21f1fbc8))
* keep k8s update waiting in case a talos update is pending ([#101](https://github.com/home-operations/tuppr/issues/101)) ([e6214a0](https://github.com/home-operations/tuppr/commit/e6214a012a3893ce47e0ca9af27b20eb046ed590))
* **kubernetesupgrade:** inject hostAliases for controlPlane endpoint hostname ([8d0bb2a](https://github.com/home-operations/tuppr/commit/8d0bb2a7f029099aeaa0af18190f220088885a39))
* **kubeupgrade:** continue to next node after partial job success ([#142](https://github.com/home-operations/tuppr/issues/142)) ([35fbe82](https://github.com/home-operations/tuppr/commit/35fbe82438b8f8cf13662ca2f446398fa94fe887))
* look for active jobs first ([fa8bcfe](https://github.com/home-operations/tuppr/commit/fa8bcfe8b78f723a5dd4a0644b3744a4fcbe11d5))
* **main:** show new version number after successful update ([#219](https://github.com/home-operations/tuppr/issues/219)) ([046989e](https://github.com/home-operations/tuppr/commit/046989e1106abe084fa57908ad03803ee085e130))
* make lint happy ([6d222c0](https://github.com/home-operations/tuppr/commit/6d222c043ee96a3c83334dfef43a9c284b4c9a8d))
* **metrics:** record previously unused job metrics and clean up on deletion ([#160](https://github.com/home-operations/tuppr/issues/160)) ([30a2c88](https://github.com/home-operations/tuppr/commit/30a2c88720f7f15cdcd89d72713c5e79770bd9f4))
* **metrics:** replace numeric phase encoding with state-set gauge pattern ([a2ebdc7](https://github.com/home-operations/tuppr/commit/a2ebdc7ebc30e654f75d71ba40414ff7a553aea3))
* **metrics:** replace numeric phase encoding with state-set gauge pattern ([#172](https://github.com/home-operations/tuppr/issues/172)) ([affd321](https://github.com/home-operations/tuppr/commit/affd3216df8eb3a7aa06e79071876b8332ea50ac))
* **mise:** update tool go (1.26.0 → 1.26.1) ([3136f73](https://github.com/home-operations/tuppr/commit/3136f7335cc860f25978549b4d9d54138ca4de79))
* **mise:** update tool go (1.26.1 → 1.26.2) ([8b7e148](https://github.com/home-operations/tuppr/commit/8b7e148bb2d35ab78ab7d7f17f608bcfbd2e3087))
* **mise:** update tool helm (4.1.3 → 4.1.4) ([508010b](https://github.com/home-operations/tuppr/commit/508010b426694b8b76a2fbfef3d5976ad7a7222e))
* modify resource requests and limits in job ([#40](https://github.com/home-operations/tuppr/issues/40)) ([c23d26f](https://github.com/home-operations/tuppr/commit/c23d26f4bf5559e7b2f1dfd03f054f90df322e5c))
* only reg k8s controller once ([b2a3701](https://github.com/home-operations/tuppr/commit/b2a3701f27e437bbcfd3b83227d245ac34f3fed9))
* oomkills and missing current image ([053fc0c](https://github.com/home-operations/tuppr/commit/053fc0c9e2c6d5acfa43c636d55def5c8d248441))
* **README:** fix talos upgrade troubleshooting command ([#79](https://github.com/home-operations/tuppr/issues/79)) ([740203e](https://github.com/home-operations/tuppr/commit/740203ed4a3a4a30334f9660948f483e72b5a55d))
* rebooting phase would never be activated ([#122](https://github.com/home-operations/tuppr/issues/122)) ([1c1240b](https://github.com/home-operations/tuppr/commit/1c1240b816ee5c5b6917fb34006e1ca8b44a24cd))
* register cache index at startup for drain ([#133](https://github.com/home-operations/tuppr/issues/133)) ([75dc830](https://github.com/home-operations/tuppr/commit/75dc8306c642da6519683a3fa5e552e5fdea90c9))
* **release-please:** always update pr with the latest changes ([1ad0add](https://github.com/home-operations/tuppr/commit/1ad0add6796d165233f4f9c573b07e17d8f203af))
* **release:** exclude v from release tag ([#146](https://github.com/home-operations/tuppr/issues/146)) ([a914a39](https://github.com/home-operations/tuppr/commit/a914a39244f78eebe8f3b38c723bb92e49d3dd8b))
* remove duplicated metrics ([dc8d1ca](https://github.com/home-operations/tuppr/commit/dc8d1caf88d3a49fd172eb628241da6e285a7681))
* Remove init container 'health' from controllers ([#17](https://github.com/home-operations/tuppr/issues/17)) ([172427f](https://github.com/home-operations/tuppr/commit/172427f462e46ded77e8c36b8097e541e73f8343))
* retry with new cert when Talos client certificate expires ([#138](https://github.com/home-operations/tuppr/issues/138)) ([b046f89](https://github.com/home-operations/tuppr/commit/b046f89f7d2d6b88a770ea7436f19ac4c8c47e5f))
* secret permission in job ([a967cd5](https://github.com/home-operations/tuppr/commit/a967cd51fb7d7e77cc1be41416c4db30fec5994e))
* secrets can indeed rotate, add refreshing client ([0dba1f5](https://github.com/home-operations/tuppr/commit/0dba1f58e3d360ea482998cecbdf492f2ab44dae))
* set default tolerations in helm chart ([90a8b07](https://github.com/home-operations/tuppr/commit/90a8b077d8f3121b4ed07ca7beaf8f7520c9f804))
* set TALOSCONFIG as env in the job ([169a8f1](https://github.com/home-operations/tuppr/commit/169a8f137a8c80dadd7dd776c09ff65226acde52))
* set talosconfig env var in job ([#51](https://github.com/home-operations/tuppr/issues/51)) ([f2d7ca7](https://github.com/home-operations/tuppr/commit/f2d7ca77554bfc176805f0908e7ac4ae5945767e))
* single node clusters would fail to upgrade talos ([#99](https://github.com/home-operations/tuppr/issues/99)) ([19dffd8](https://github.com/home-operations/tuppr/commit/19dffd8715cdf31929dc75f5e58932035499a86e))
* sync over rbac changes to the helm chart ([154e734](https://github.com/home-operations/tuppr/commit/154e7344915706c06ea34fd257dd2016b4b869e3))
* talos sa changes ([6f9676e](https://github.com/home-operations/tuppr/commit/6f9676e01716871e57dbaa0a8efe10c5468bcb28))
* **talosupgrade:** fix image patching ([52611f9](https://github.com/home-operations/tuppr/commit/52611f934158b11c81da75f051709854778a7f06))
* **talosupgrade:** preserve factory installer flavor across upgrades ([fd10c26](https://github.com/home-operations/tuppr/commit/fd10c2617d25c937c551291fe5fd5fefd2670829))
* **talosupgrade:** retry on transient errors ([#113](https://github.com/home-operations/tuppr/issues/113)) ([f13cd3e](https://github.com/home-operations/tuppr/commit/f13cd3e557e21fad21391a28bc07d4d90b2adea2))
* tofu flag ordering in e2e cleanup ([e007b08](https://github.com/home-operations/tuppr/commit/e007b08a5dfea7a9fae5638f9e87188cad933194))
* try to account for single node clusters and set PriorityClassName ([6021e42](https://github.com/home-operations/tuppr/commit/6021e425fa828ff1bab653c9877be3412d9b3e0d))
* update talosclient to remove needless logs and simplify checks ([180edda](https://github.com/home-operations/tuppr/commit/180edda912b2be54d313cc115244b065006f96b1))
* update talosconfig secret perms to match others ([fc1cae1](https://github.com/home-operations/tuppr/commit/fc1cae1e36eed7a259bcd6c1ec8fd6d893a4a426))
* update timeouts across the board ([50fd4a6](https://github.com/home-operations/tuppr/commit/50fd4a6831484fef0ca85535d8151b85fb595ffa))
* use github app token to create a new tag to fix ga loop protection ([#151](https://github.com/home-operations/tuppr/issues/151)) ([61936a9](https://github.com/home-operations/tuppr/commit/61936a967c8461568a24a549e041027fb80f0262))
* use mise for ci ([088df70](https://github.com/home-operations/tuppr/commit/088df70926b74d39ca6c9bf17ac7706d41a1f71b))
* use new imager approach for e2e bootstrap ([#190](https://github.com/home-operations/tuppr/issues/190)) ([5f429b6](https://github.com/home-operations/tuppr/commit/5f429b661d321d89fb48552a7cc61c4f6ef0ede4))
* wait for node to be ready before verifying upgrade ([c069ec5](https://github.com/home-operations/tuppr/commit/c069ec5344dfc1198329850d07b99acf031e6aa9))
* weight range is onlt 1-100 ([6219d9a](https://github.com/home-operations/tuppr/commit/6219d9ace9a64460523fb6a0b9ac057089a56ce0))
* workaround for tofu cleanup state lock ([#139](https://github.com/home-operations/tuppr/issues/139)) ([89f8b07](https://github.com/home-operations/tuppr/commit/89f8b07c01655fb903380b64b4482ab6236d0b30))


### Documentation

* remove list of metrics ([fab1f4b](https://github.com/home-operations/tuppr/commit/fab1f4be25d468c37fa692065b9afa458ac2346e))
* simplify the contributors.md ([be7794c](https://github.com/home-operations/tuppr/commit/be7794c493d9b7599dccaf1844deb058b738ba8c))
* update readme ([d2f9d16](https://github.com/home-operations/tuppr/commit/d2f9d16c2b9cdc80d0c7efca9e4ce880d5b7a980))


### Miscellaneous Chores

* add in locking ([a62a770](https://github.com/home-operations/tuppr/commit/a62a7703a5375b582807f68f1d7f9ca3bfcecbd2))
* add in safer job handling ([da1ffe5](https://github.com/home-operations/tuppr/commit/da1ffe561fd691112a5a55ff82b559f9016d936b))
* add kubernetes controller logic ([ec29a97](https://github.com/home-operations/tuppr/commit/ec29a97e3b7150457849d38e288e51c1054a6da1))
* add kubernetes controller logic ([4f87819](https://github.com/home-operations/tuppr/commit/4f87819d4aa957ba79daa9cd513bd1a12c2edd8d))
* add mise config ([4b4f45c](https://github.com/home-operations/tuppr/commit/4b4f45cfa23515e128f6a6349f1933133281e667))
* add TerminatingOrFailed podreplacementstrat ([0fa1f8e](https://github.com/home-operations/tuppr/commit/0fa1f8eb212a6853db8e41be87fd02a6ed3faec7))
* add TerminatingOrFailed podreplacementstrat ([7ab5dfe](https://github.com/home-operations/tuppr/commit/7ab5dfec5aa4e86d2edb7625dedf8db9da6da3cc))
* add workflow_dispatch trigger to release workflow ([f50742e](https://github.com/home-operations/tuppr/commit/f50742e7da04796010b3a09b7c88a7cc60edfde4))
* another commit ([2087188](https://github.com/home-operations/tuppr/commit/2087188c0be081ab6a8abcfbd7e3caa587c76644))
* antiaffinity ([7dab5d8](https://github.com/home-operations/tuppr/commit/7dab5d8e44b43487dc7069e7d35ec59b33d858b9))
* backOffLimit is a thing too claude ([eb5368a](https://github.com/home-operations/tuppr/commit/eb5368a123350e190cfb885b6c81ded3519c3e27))
* change draft configuration to draft-pull-request ([5475a40](https://github.com/home-operations/tuppr/commit/5475a402d0fa7fc75027c38dfc63ef86e2864f44))
* charts dir ([20b57f1](https://github.com/home-operations/tuppr/commit/20b57f1d6982d3a8e66f31a26b667553cf1816d6))
* **charts:** expose priorityClassName ([eca344f](https://github.com/home-operations/tuppr/commit/eca344f8d658d9e585c650344f11a5857dedf8fa))
* **ci:** tidy up github actions ([d7ef6e3](https://github.com/home-operations/tuppr/commit/d7ef6e31d919000f0a1cca419abfd25cc58f7e73))
* clean up helm chart crd folder ([006d2c1](https://github.com/home-operations/tuppr/commit/006d2c13190d0ce09ddd3b1cc731a32caa22ea52))
* controller fixes ([a4f1131](https://github.com/home-operations/tuppr/commit/a4f11310383da9c2a705b15831a32d0a1a332fd5))
* **dashboard:** import the file as json ([d1021ed](https://github.com/home-operations/tuppr/commit/d1021ed971f28167bfae94b3de97a66aec0f7f6f))
* **deps:** update k8s.io/utils digest (0af2bda → bc988d5) ([#21](https://github.com/home-operations/tuppr/issues/21)) ([f8b9433](https://github.com/home-operations/tuppr/commit/f8b94333cb10ff8bd46f4447632f3b5377993d62))
* **deps:** update k8s.io/utils digest (0fe9cd7 → 914a6e7) ([#71](https://github.com/home-operations/tuppr/issues/71)) ([9d9d10c](https://github.com/home-operations/tuppr/commit/9d9d10c772752e10d74685d61f54854c8403fd24))
* **deps:** update k8s.io/utils digest (383b50a → 718f0e5) ([#60](https://github.com/home-operations/tuppr/issues/60)) ([7dc7d30](https://github.com/home-operations/tuppr/commit/7dc7d30b2d44edf12d1e1104ddea949980aa0bfc))
* **deps:** update k8s.io/utils digest (3ea5e8c → 0af2bda) ([9bfe55f](https://github.com/home-operations/tuppr/commit/9bfe55f8c7c1d6b8472f2e97e3a8f0e8aedfa246))
* **deps:** update k8s.io/utils digest (718f0e5 → 0fe9cd7) ([#67](https://github.com/home-operations/tuppr/issues/67)) ([0561a71](https://github.com/home-operations/tuppr/commit/0561a718e05e6d660b189bddce4b289fd3c3bc8d))
* **deps:** update k8s.io/utils digest (914a6e7 → b8788ab) ([#83](https://github.com/home-operations/tuppr/issues/83)) ([6d8cfb7](https://github.com/home-operations/tuppr/commit/6d8cfb707b01f76c94296debe9c62b2e0d482113))
* **deps:** update k8s.io/utils digest (98d557b → 9d40a56) ([#57](https://github.com/home-operations/tuppr/issues/57)) ([1b422b1](https://github.com/home-operations/tuppr/commit/1b422b1a4a6f48a90ee7b5813152316a2c8ab1cd))
* **deps:** update k8s.io/utils digest (9d40a56 → 383b50a) ([#59](https://github.com/home-operations/tuppr/issues/59)) ([8bb68e3](https://github.com/home-operations/tuppr/commit/8bb68e3409d57b14d2cb6e4f4232d0b91c6677bd))
* **deps:** update k8s.io/utils digest (b8788ab → 28399d8) ([#189](https://github.com/home-operations/tuppr/issues/189)) ([2b31588](https://github.com/home-operations/tuppr/commit/2b31588bdb3f22ae8a86131ec76bed3ba1e2bbf1))
* **deps:** update k8s.io/utils digest (bc988d5 → 98d557b) ([#55](https://github.com/home-operations/tuppr/issues/55)) ([8d5067a](https://github.com/home-operations/tuppr/commit/8d5067a1137019850f41c859c8789c9aaceced3d))
* **helm:** support envs, volumes and volume mounts ([#104](https://github.com/home-operations/tuppr/issues/104)) ([7d72425](https://github.com/home-operations/tuppr/commit/7d72425bb66ea085a91834267d437ded064c9d47))
* implement nodeSelectorExprs ([4819f82](https://github.com/home-operations/tuppr/commit/4819f82c6c4383cfd2b825b3b8207eb2d344a349))
* increase number of retries ([00ea6d6](https://github.com/home-operations/tuppr/commit/00ea6d6b461a8ae54dbad9ca0eb0bad13ab52dae))
* initial commit ([4a79c84](https://github.com/home-operations/tuppr/commit/4a79c84b31fe0055ad1105e15faafddca9a82cfb))
* **main:** release 0.0.76 ([#145](https://github.com/home-operations/tuppr/issues/145)) ([87e3a49](https://github.com/home-operations/tuppr/commit/87e3a492ea2aa47b56346eb644a55dadf4015456))
* **main:** release 0.0.77 ([#147](https://github.com/home-operations/tuppr/issues/147)) ([4b0ac8c](https://github.com/home-operations/tuppr/commit/4b0ac8cd7f54759760093febbef636fd7bd7c908))
* **main:** release 0.0.78 ([#149](https://github.com/home-operations/tuppr/issues/149)) ([1522e54](https://github.com/home-operations/tuppr/commit/1522e54859bda51f86764a42153a5f3487fa04be))
* **main:** release 0.0.79 ([#152](https://github.com/home-operations/tuppr/issues/152)) ([2feb097](https://github.com/home-operations/tuppr/commit/2feb097cc8584d9bddb0af9abc9c0602bafb82fa))
* **main:** release 0.0.80 ([#159](https://github.com/home-operations/tuppr/issues/159)) ([b47d689](https://github.com/home-operations/tuppr/commit/b47d689f2657e5cc32da029534fd1dc98f9245ee))
* **main:** release 0.1.0 ([#162](https://github.com/home-operations/tuppr/issues/162)) ([1dfb6eb](https://github.com/home-operations/tuppr/commit/1dfb6eb28b40d52fdc0f7cb5b5a06816513c6401))
* **main:** release 0.1.1 ([#176](https://github.com/home-operations/tuppr/issues/176)) ([6dc1936](https://github.com/home-operations/tuppr/commit/6dc1936b6995d0ab96a9290774a03c1a9db1af55))
* **main:** release 0.1.10 ([#222](https://github.com/home-operations/tuppr/issues/222)) ([bc7d023](https://github.com/home-operations/tuppr/commit/bc7d0230644b1b727fa4e7019f6ec82d72ea9985))
* **main:** release 0.1.11 ([#232](https://github.com/home-operations/tuppr/issues/232)) ([4611092](https://github.com/home-operations/tuppr/commit/46110920ba4e1aec241df2293a94337705813470))
* **main:** release 0.1.12 ([#234](https://github.com/home-operations/tuppr/issues/234)) ([767fb55](https://github.com/home-operations/tuppr/commit/767fb55dcbd816ef5da4c1ef2fdae33cd756b82b))
* **main:** release 0.1.13 ([#239](https://github.com/home-operations/tuppr/issues/239)) ([094c393](https://github.com/home-operations/tuppr/commit/094c393559e6c096a1275d95ce4b4bfd0231f5d9))
* **main:** release 0.1.14 ([#240](https://github.com/home-operations/tuppr/issues/240)) ([38c73af](https://github.com/home-operations/tuppr/commit/38c73af0b9e566a76bd475bfa7ef01af96d8430c))
* **main:** release 0.1.15 ([#242](https://github.com/home-operations/tuppr/issues/242)) ([5674c8a](https://github.com/home-operations/tuppr/commit/5674c8a46dba77b29c8506e0cbad5d7711f9025f))
* **main:** release 0.1.16 ([#243](https://github.com/home-operations/tuppr/issues/243)) ([c201a21](https://github.com/home-operations/tuppr/commit/c201a2109d0c564c82af8216812c95f598587776))
* **main:** release 0.1.17 ([#244](https://github.com/home-operations/tuppr/issues/244)) ([113e0d7](https://github.com/home-operations/tuppr/commit/113e0d786f000de8a34be684c73f5bed1744fec7))
* **main:** release 0.1.18 ([#245](https://github.com/home-operations/tuppr/issues/245)) ([e2298e0](https://github.com/home-operations/tuppr/commit/e2298e073620211adf87a8fc8594c3f48dbc70bf))
* **main:** release 0.1.19 ([#246](https://github.com/home-operations/tuppr/issues/246)) ([208626c](https://github.com/home-operations/tuppr/commit/208626cb79a251b2f4fb001bd40eb4be1d318b17))
* **main:** release 0.1.2 ([#180](https://github.com/home-operations/tuppr/issues/180)) ([bffb1fb](https://github.com/home-operations/tuppr/commit/bffb1fbd80c42273f72ef1b321434b534589ee23))
* **main:** release 0.1.20 ([#247](https://github.com/home-operations/tuppr/issues/247)) ([1b0bfe2](https://github.com/home-operations/tuppr/commit/1b0bfe2f031230051b6e51c91a4e8ce8fe25af55))
* **main:** release 0.1.21 ([#249](https://github.com/home-operations/tuppr/issues/249)) ([c8aedf3](https://github.com/home-operations/tuppr/commit/c8aedf37f3143eee7d55b6bf01a3de746142eca9))
* **main:** release 0.1.22 ([#251](https://github.com/home-operations/tuppr/issues/251)) ([dea7b21](https://github.com/home-operations/tuppr/commit/dea7b212f9792d5351a6172d2978865ed1ae0b0a))
* **main:** release 0.1.23 ([#253](https://github.com/home-operations/tuppr/issues/253)) ([81e6804](https://github.com/home-operations/tuppr/commit/81e6804198891e387a5c2e2483505a6c1da4e549))
* **main:** release 0.1.3 ([#182](https://github.com/home-operations/tuppr/issues/182)) ([1456ad2](https://github.com/home-operations/tuppr/commit/1456ad29c62a3e5bba5bfd0e6606b9a6fe366fc9))
* **main:** release 0.1.4 ([#195](https://github.com/home-operations/tuppr/issues/195)) ([6ccdfc3](https://github.com/home-operations/tuppr/commit/6ccdfc349cadcd6e5a680dac61b000089097b408))
* **main:** release 0.1.5 ([#200](https://github.com/home-operations/tuppr/issues/200)) ([693afbf](https://github.com/home-operations/tuppr/commit/693afbfe312c1c8304d622b38d187b1a55a2d73e))
* **main:** release 0.1.6 ([#204](https://github.com/home-operations/tuppr/issues/204)) ([720c4d2](https://github.com/home-operations/tuppr/commit/720c4d2bbd716fd21cd37cfa1109a2b96d49300e))
* **main:** release 0.1.7 ([#207](https://github.com/home-operations/tuppr/issues/207)) ([5621094](https://github.com/home-operations/tuppr/commit/56210946fdb3dad21c241302abeeb6f41ce65f3c))
* **main:** release 0.1.8 ([#210](https://github.com/home-operations/tuppr/issues/210)) ([81da60d](https://github.com/home-operations/tuppr/commit/81da60d500938dbbb46fc48ea41e6f8ff07ed505))
* **main:** release 0.1.9 ([#218](https://github.com/home-operations/tuppr/issues/218)) ([4f600d7](https://github.com/home-operations/tuppr/commit/4f600d72c1640cad2eba4217e3185af2048074d7))
* make the linter happyv2 ([fcdf126](https://github.com/home-operations/tuppr/commit/fcdf126b24578d27a7cc0c353b59ed521b879f61))
* **metrics:** add empty data at startup ([bc96eb0](https://github.com/home-operations/tuppr/commit/bc96eb0fcd608d2fbaa61fd890cd9ea43fb89398))
* modify E2E workflow triggers for pull requests ([0108dcb](https://github.com/home-operations/tuppr/commit/0108dcbf1a966dc37393e0bc0f8dc33df9823e06))
* more workflows ([143d26c](https://github.com/home-operations/tuppr/commit/143d26cc30d7a2795422dfc2df3e0ef8918c5a31))
* more workflows ([122e4e1](https://github.com/home-operations/tuppr/commit/122e4e1c27097ea32fdb0cd19bdc744eb775dde7))
* move deps to mise ([ecdcc52](https://github.com/home-operations/tuppr/commit/ecdcc52ed78915f5f30344b71cb79a97678e65d0))
* preserve is not a thing anymore ([2101471](https://github.com/home-operations/tuppr/commit/2101471b4bb4cb1c12808dd0534c54bbc5e4b442))
* reduce github action usage by improving starting event ([#116](https://github.com/home-operations/tuppr/issues/116)) ([c5737e4](https://github.com/home-operations/tuppr/commit/c5737e4c03f4a0681c0699466f65b8ec8cb153a0))
* refactor coordinator rules ([#114](https://github.com/home-operations/tuppr/issues/114)) ([fc500dd](https://github.com/home-operations/tuppr/commit/fc500dd73e275e2843d515c01903119f7c05ff62))
* refactor renovate workflow to use gh CLI commands ([098fa4a](https://github.com/home-operations/tuppr/commit/098fa4a27967d4f8cb4556e7c96ac20bc585bb37))
* refactor to talosupgrade ([ce3644c](https://github.com/home-operations/tuppr/commit/ce3644cba3ef647bdb4836b2b28fb2209cbf9ea3))
* release 0.1.16 ([63247a2](https://github.com/home-operations/tuppr/commit/63247a2886568f7b027e98e649617d57b04c557a))
* release 0.1.24 ([6bd6ce4](https://github.com/home-operations/tuppr/commit/6bd6ce4cc89618ff430f7034c63f4d1a59925782))
* release 0.1.3 ([de7b94e](https://github.com/home-operations/tuppr/commit/de7b94ea7336c9fee956ab142e8dc8292a493f29))
* release 0.1.8 ([6e148f1](https://github.com/home-operations/tuppr/commit/6e148f1b3a2fc47d365b9751f32022eb433c0042))
* **release-please:** include a bunch of sections for now ([4434848](https://github.com/home-operations/tuppr/commit/4434848260d9e6ed745cb832988a2dfe23c39f2f))
* remove deprecated functions usage ([d6050da](https://github.com/home-operations/tuppr/commit/d6050dace5f447966ef3a409ae2f6afc2bcef566))
* remove unused func ([b967ef7](https://github.com/home-operations/tuppr/commit/b967ef769f7808f83a9e5a10169c80dabb96c8dc))
* rename group from upgrade to talup ([1b0cd2b](https://github.com/home-operations/tuppr/commit/1b0cd2b346f8163069ece0cba7d853d637c6352d))
* rename to tuppr ([a670181](https://github.com/home-operations/tuppr/commit/a67018129256843c574f7a8964efcf9dfb69c288))
* Rename volume and volume mount from 'talos' to 'talosconfig' ([ebe590b](https://github.com/home-operations/tuppr/commit/ebe590b13ffa766f18b53a496346818f370ec584))
* requeue when waiting for node to be ready ([#106](https://github.com/home-operations/tuppr/issues/106)) ([36e1a2e](https://github.com/home-operations/tuppr/commit/36e1a2e5a9de6c469fce270aa577fb73cfe5701c))
* set release please PRs to draft ([f6836ae](https://github.com/home-operations/tuppr/commit/f6836aee7d88c4899e356b8c8ef929f1fbe8dbab))
* thomas suggestions ([e546e9e](https://github.com/home-operations/tuppr/commit/e546e9ed326a2abb64797f979c6138a167d55c0a))
* thomas suggestions ([daa831a](https://github.com/home-operations/tuppr/commit/daa831afd33c9139559612435ed2a7732bc287e3))
* thomas suggestions ([b9e31cb](https://github.com/home-operations/tuppr/commit/b9e31cb563a12179c0fd9a8bceecb5ed046c3630))
* update chart ([7610bb4](https://github.com/home-operations/tuppr/commit/7610bb4049e33156063757077906735404c6aa75))
* update chart ([dc432c4](https://github.com/home-operations/tuppr/commit/dc432c4b8323521148611ac9f7d2a57ec6702f4d))
* update controller logic, add release workflow ([ad99acb](https://github.com/home-operations/tuppr/commit/ad99acb816c5008bce448df1424e326d43db9f18))
* update controller logic, add release workflow ([686c633](https://github.com/home-operations/tuppr/commit/686c6337e0f21bd50e6f2d7c07b4330190ddb787))
* update generated files ([6c078fb](https://github.com/home-operations/tuppr/commit/6c078fb780c315d76d5dfc4500f2935dbe190d1d))
* update manifests ([7c45ce0](https://github.com/home-operations/tuppr/commit/7c45ce0062d6696d4272fa47537b74a8431d6a5b))
* update paths in e2e workflow ([cff0cbc](https://github.com/home-operations/tuppr/commit/cff0cbcbebf5cffa0650fab9e453458dcd5cff1e))
* update PROJECT ([3dde36a](https://github.com/home-operations/tuppr/commit/3dde36a27e609012f52527216a14c5a2362a5877))
* update readme ([afdc7d6](https://github.com/home-operations/tuppr/commit/afdc7d6e7ebab9d07bed087073505e97824b7356))
* update readme ([889ce2e](https://github.com/home-operations/tuppr/commit/889ce2e61c762debf5a835bd6417b097518746d5))
* update readme ([d53e7ec](https://github.com/home-operations/tuppr/commit/d53e7ec95905619c6d8149ad51c7cc5e54fc216f))
* update readme ([e79a3e5](https://github.com/home-operations/tuppr/commit/e79a3e55ccaa91fc47a86e61a0b39026dbd2b7e0))
* update readme ([a2e266b](https://github.com/home-operations/tuppr/commit/a2e266b2bbeb2f5fa65d68efa9675b6b972f5579))
* update readme ([e3c4a39](https://github.com/home-operations/tuppr/commit/e3c4a39025cb2251674146aac9947cf56f473fb0))
* update readme ([9d3fec7](https://github.com/home-operations/tuppr/commit/9d3fec746db6e0b33c3dd19f7ccd009cf5d0a234))
* update readme ([ab8c6d1](https://github.com/home-operations/tuppr/commit/ab8c6d16a729ef65c0d41dd5baeb477d2b56951e))
* update readme ([56c2037](https://github.com/home-operations/tuppr/commit/56c20375c9515f53036db0e8a4245695f14716c1))
* update readme ([3183ea6](https://github.com/home-operations/tuppr/commit/3183ea6fdfaa212dc051be2bdbd0441fab381049))
* update readme ([ec66bd9](https://github.com/home-operations/tuppr/commit/ec66bd93f82126f2752cb6613a541f240d19c9e1))
* update readme ([74c0f2d](https://github.com/home-operations/tuppr/commit/74c0f2dcfcacf3186825ac8d6e283b8ed8ae58bf))
* update readme ([e7503e7](https://github.com/home-operations/tuppr/commit/e7503e75adfb183caecb8509fcc45efaa5442ef7))
* update readme ([4709f4a](https://github.com/home-operations/tuppr/commit/4709f4a9576ec3e32db2bd8861c7340281b9122f))
* update readme with safe upgrade paths ([#118](https://github.com/home-operations/tuppr/issues/118)) ([3f64754](https://github.com/home-operations/tuppr/commit/3f64754a95ef5660d0b1377f8ad33e1646e7e953))
* update workflows ([b02ba22](https://github.com/home-operations/tuppr/commit/b02ba2201466eded1e2936354a759b758451b2f6))
* update workflows ([2c907e4](https://github.com/home-operations/tuppr/commit/2c907e48e032c51d94c85d322ad0cda310cc4c56))
* update workflows ([bfdc9b8](https://github.com/home-operations/tuppr/commit/bfdc9b8e43af6dfc0ff63ca51c8d6e048ed7e78a))
* update workflows ([c346517](https://github.com/home-operations/tuppr/commit/c3465171c813795010d6a57a895034e60c8bebff))
* update workflows ([e7c9781](https://github.com/home-operations/tuppr/commit/e7c978177eae112815993b4f979812a84340cdd3))
* updates ([7bad574](https://github.com/home-operations/tuppr/commit/7bad574607704a12c36c828c36743c104764ef5f))
* updates ([9971571](https://github.com/home-operations/tuppr/commit/9971571ba5e363c563ffebae4745fff1da536bd9))
* updates ([c353f99](https://github.com/home-operations/tuppr/commit/c353f999775a07fbe2d2af1a90f2c24c042d6062))
* updates ([0709b3e](https://github.com/home-operations/tuppr/commit/0709b3e421b15a8007c33b4bb1f86d10e0d813ad))
* updates ([02bdd67](https://github.com/home-operations/tuppr/commit/02bdd67fe1a9c1ebc5f820e4fe28bccd7a747970))
* updates ([7ea8523](https://github.com/home-operations/tuppr/commit/7ea85235053a32a92b0c8246d9c6f349c3b3994e))
* updates ([5c39dbb](https://github.com/home-operations/tuppr/commit/5c39dbb7e63d6b4f5406c69f0d42132507ab2694))
* updates ([22b4f64](https://github.com/home-operations/tuppr/commit/22b4f64d211e633da2b3366c44b9d0800e7d1960))
* updates ([99b9dbe](https://github.com/home-operations/tuppr/commit/99b9dbe0e9c2b3b8448f7ed55616433e3f82f51c))
* updates ([c0d4ef2](https://github.com/home-operations/tuppr/commit/c0d4ef2cf967df4944f50eb5ae93dcc42fd09fbc))
* updates ([2384c00](https://github.com/home-operations/tuppr/commit/2384c00b465f52dd923e8741fc61d2a71d2df1e9))
* updates ([760ab32](https://github.com/home-operations/tuppr/commit/760ab329073d3c0515004c548e039c3734502b40))
* we almost linux kernel now ([6809435](https://github.com/home-operations/tuppr/commit/68094352a54d4abdd64aaf2dec769ff17abaaea0))
* workflow updates ([7723868](https://github.com/home-operations/tuppr/commit/772386831dcec03c7cab10e39c5a8f50735fa58d))
* working talos client? ([6a02c2f](https://github.com/home-operations/tuppr/commit/6a02c2f433641c264aff1f120ea2f5a866386942))
* working talos client? ([9c70947](https://github.com/home-operations/tuppr/commit/9c70947ecf0d3b84676808c85b1fc6fc66d80be1))


### Code Refactoring

* crd spec again ([25af77a](https://github.com/home-operations/tuppr/commit/25af77a345ed6edd64e77459ce707a24a235a760))
* crds - see README.md ([11497fd](https://github.com/home-operations/tuppr/commit/11497fd6b61ffaeffb3f06a4e85cf216dd0588aa))
* extract audit to a shared package ([d8c76d7](https://github.com/home-operations/tuppr/commit/d8c76d733db8fbf362b5b2e70a8321dafb27e4ae))
* healthCheckExprs to healthChecks ([1fe8fe5](https://github.com/home-operations/tuppr/commit/1fe8fe5cd59a763e16a8fb4ad03d8f3bbfd75010))
* **jobs:** move duplication into a single package ([#154](https://github.com/home-operations/tuppr/issues/154)) ([083b80b](https://github.com/home-operations/tuppr/commit/083b80b543f3e4f63d170ee0b906cb14db8d2e17))
* make upgrader follow the same architecture ([#156](https://github.com/home-operations/tuppr/issues/156)) ([274a12c](https://github.com/home-operations/tuppr/commit/274a12cad102723b8608ddd95d65a064b941ede1))
* make webhook validation logic DRY ([#98](https://github.com/home-operations/tuppr/issues/98)) ([f88d067](https://github.com/home-operations/tuppr/commit/f88d06765777ea3b8dd98a3bb0bdf65967cd65a2))
* nodeSelectorExprs to nodeSelectorTerms ([b52abd2](https://github.com/home-operations/tuppr/commit/b52abd2aced4d039ef3f35b7238b9f2316772e3d))
* nodeSelectorTerms to matchNodes ([eba5bb7](https://github.com/home-operations/tuppr/commit/eba5bb790d2e836b3c4af542bd38a2197cf0488f))
* only allow one talosupgrade and one kubernetesupgrade per cluster ([ebdc17d](https://github.com/home-operations/tuppr/commit/ebdc17ddbaacfa30c50e213924d1a51560644839))
* remove image field from crd and replace with version, also refactor with using the talos sdk instead of soley relying on kubernetes to give us the info we need ([211e7dd](https://github.com/home-operations/tuppr/commit/211e7dd60cd2db69f290cab6a6a2dfa1b7d11dc3))
* schematic id no longer present in TalosUpgrade ([4c06fa3](https://github.com/home-operations/tuppr/commit/4c06fa338d8f7e52c55498f23055159dab9519e0))
* split files structure ([#111](https://github.com/home-operations/tuppr/issues/111)) ([d1d7677](https://github.com/home-operations/tuppr/commit/d1d7677ef5bcce053a6f66724234aad1d7270717))
* update talosclient to use default talosconfig found in controller ([71211aa](https://github.com/home-operations/tuppr/commit/71211aa6eea743f87b19248cb92b2b6671bedf4e))


### Continuous Integration

* **github-action:** Update action actions/checkout (v5.0.1 → v6.0.0) ([#42](https://github.com/home-operations/tuppr/issues/42)) ([63e8105](https://github.com/home-operations/tuppr/commit/63e8105a692d5c644ea9a0fc4a471a8b6e49b445))
* **github-action:** Update action actions/create-github-app-token (v2.2.2 → v3.0.0) ([#184](https://github.com/home-operations/tuppr/issues/184)) ([bd32345](https://github.com/home-operations/tuppr/commit/bd32345b12387a927c766b65db10fa376de13985))
* **github-action:** Update action azure/setup-helm (v4.3.1 → v5.0.0) ([#191](https://github.com/home-operations/tuppr/issues/191)) ([6c1aa35](https://github.com/home-operations/tuppr/commit/6c1aa359d62998b4ba8fdd4fbbf84e1e5317ef06))
* **github-action:** Update action codex-/return-dispatch (v2.1.0 → v3.0.0) ([#44](https://github.com/home-operations/tuppr/issues/44)) ([f2531bb](https://github.com/home-operations/tuppr/commit/f2531bb19475c7ffd892b8397667d5e1674f8be4))
* **github-action:** Update action docker/build-push-action (v6.19.2 → v7.0.0) ([#170](https://github.com/home-operations/tuppr/issues/170)) ([6577219](https://github.com/home-operations/tuppr/commit/6577219ab2fbe52632687043e180174382a4543b))
* **github-action:** Update action docker/login-action (v3.7.0 → v4.0.0) ([#161](https://github.com/home-operations/tuppr/issues/161)) ([325e55b](https://github.com/home-operations/tuppr/commit/325e55bfa4de170625f7d9a5c5f69347f060027e))
* **github-action:** Update action docker/metadata-action (v5.10.0 → v6.0.0) ([#169](https://github.com/home-operations/tuppr/issues/169)) ([fdfc061](https://github.com/home-operations/tuppr/commit/fdfc06130b14d4590df49b33df66a1c0c011d593))
* **github-action:** Update action docker/setup-buildx-action (v3.12.0 → v4.0.0) ([#166](https://github.com/home-operations/tuppr/issues/166)) ([14ac54e](https://github.com/home-operations/tuppr/commit/14ac54e11a9c71c49c60dda17dc6a866bff7829a))
* **github-action:** Update action golangci/golangci-lint-action (v8.0.0 → v9.0.0) ([#38](https://github.com/home-operations/tuppr/issues/38)) ([0f9cea5](https://github.com/home-operations/tuppr/commit/0f9cea56383842530381ea3bf60378a40cb5820c))
* **github-action:** Update action googleapis/release-please-action (v4.4.1 → v5) ([#208](https://github.com/home-operations/tuppr/issues/208)) ([870ee06](https://github.com/home-operations/tuppr/commit/870ee06ea69a247f2203ee61c340e05ab2b7d52a))
* **github-action:** Update action jdx/mise-action (v3.6.3 → v4.0.0) ([#183](https://github.com/home-operations/tuppr/issues/183)) ([79badd3](https://github.com/home-operations/tuppr/commit/79badd34530377d6f2c74c75da5e9e7e04cef22e))
* **github-action:** Update GitHub Artifact Actions (major) ([#136](https://github.com/home-operations/tuppr/issues/136)) ([d8e721f](https://github.com/home-operations/tuppr/commit/d8e721f63435472a75e473ef7b8dc88404cd6945))
* **github-action:** Update GitHub Artifact Actions (major) ([#30](https://github.com/home-operations/tuppr/issues/30)) ([a00ea59](https://github.com/home-operations/tuppr/commit/a00ea59192c1c054cfab61ce26d4ce5a736b6c16))
* **github-action:** Update GitHub Artifact Actions (major) ([#49](https://github.com/home-operations/tuppr/issues/49)) ([700d1b3](https://github.com/home-operations/tuppr/commit/700d1b35cd4e6bb015a20440fba9a18a24c81e32))

## [0.1.23](https://github.com/home-operations/tuppr/compare/0.1.22...0.1.23) (2026-05-07)


### Features

* **kubernetesupgrade:** removes superflous version ([#250](https://github.com/home-operations/tuppr/issues/250)) ([2a037ff](https://github.com/home-operations/tuppr/commit/2a037ff98db2026e1e1a6d1ff0a306bad2590a1b))
* **mise:** update tool kustomize (5.6.0 → 5.8.1) ([82ad48f](https://github.com/home-operations/tuppr/commit/82ad48f5648d73c0b5cc201b12e90e077bff8205))
* **mise:** update tool operator-sdk (1.41.1 → 1.42.2) ([160df5c](https://github.com/home-operations/tuppr/commit/160df5cfac86b4fd5c957a47dd336d2f1f54280e))

## [0.1.22](https://github.com/home-operations/tuppr/compare/0.1.21...0.1.22) (2026-05-06)


### Features

* add node watching for kubernetesupgrade ([1cd9cb7](https://github.com/home-operations/tuppr/commit/1cd9cb76b025845a96db3ec45a2a80a8176e6459))
* **mise:** update tool aqua:operator-framework/operator-registry (1.55.0 → 1.67.0) ([ac02ccd](https://github.com/home-operations/tuppr/commit/ac02ccd3f4f935abf46eff97578a0b923876ec2b))
* **mise:** update tool kube-controller-tools (v0.18.0 → v0.21.0) ([e7f7689](https://github.com/home-operations/tuppr/commit/e7f7689508d401fb7de3f4ba1fbeb015474465df))


### Bug Fixes

* use mise for ci ([e03f69a](https://github.com/home-operations/tuppr/commit/e03f69a729e75a28f17c2e84087d6f6680368c07))


### Miscellaneous Chores

* move deps to mise ([a9e3ad1](https://github.com/home-operations/tuppr/commit/a9e3ad1f14b5d5702a632a7129a66a53b990a730))


### Code Refactoring

* extract audit to a shared package ([2f4e8b5](https://github.com/home-operations/tuppr/commit/2f4e8b5dbfe4900bb64dd52e9f4fcec07f5dcbbb))

## [0.1.21](https://github.com/home-operations/tuppr/compare/0.1.20...0.1.21) (2026-05-05)


### Features

* watch nodes instead ([8f46e37](https://github.com/home-operations/tuppr/commit/8f46e37185cb75ce88442de5f367d88df720a226))


### Miscellaneous Chores

* increase number of retries ([8d07361](https://github.com/home-operations/tuppr/commit/8d07361daa27f390af6905155b5775e3d3763d8a))

## [0.1.20](https://github.com/home-operations/tuppr/compare/0.1.19...0.1.20) (2026-05-05)


### Features

* add the build version ([2595b05](https://github.com/home-operations/tuppr/commit/2595b05a35349177df93efafc1f219577ac2cab9))
* check for drift in talosUpgrade or kubernetesUpgrade ([caf239b](https://github.com/home-operations/tuppr/commit/caf239bd818616f9487b155d339c23fd16d0c616))
* **dashboards:** add hooks to dashboards ([c7c1e8e](https://github.com/home-operations/tuppr/commit/c7c1e8e1c9fd938ed565d3b698c65726f1976100))
* improve talos upgrade alerting rules ([a40c7cd](https://github.com/home-operations/tuppr/commit/a40c7cda333ae6243b6cc4d72f7093e3e80e2a03))


### Bug Fixes

* fix lint and tests ([b1269bc](https://github.com/home-operations/tuppr/commit/b1269bcc88560715d36e0eec103078a1d52ca261))
* remove duplicated metrics ([1f5c48c](https://github.com/home-operations/tuppr/commit/1f5c48caeaaa51237c5555e5f3eb075f338f1832))


### Documentation

* remove list of metrics ([931045a](https://github.com/home-operations/tuppr/commit/931045a17dd9774c7188e8e69f462149afe22f30))

## [0.1.19](https://github.com/home-operations/tuppr/compare/0.1.18...0.1.19) (2026-05-05)


### Features

* improve metrics and grafanadashboard ([0aef4fa](https://github.com/home-operations/tuppr/commit/0aef4fac60513033a2d8a17edb2c82a1234bc231))


### Miscellaneous Chores

* **metrics:** add empty data at startup ([f79df1f](https://github.com/home-operations/tuppr/commit/f79df1f6522e3bbc09cf19a62594dc7268a03dc7))

## [0.1.18](https://github.com/home-operations/tuppr/compare/0.1.17...0.1.18) (2026-05-04)


### Bug Fixes

* add missing reporter ([ba40626](https://github.com/home-operations/tuppr/commit/ba4062678b2373b84c6f97bd9a05d2110a62d022))

## [0.1.17](https://github.com/home-operations/tuppr/compare/0.1.16...0.1.17) (2026-05-04)


### Bug Fixes

* correct indent of templates ([63e88ec](https://github.com/home-operations/tuppr/commit/63e88eca2a28fc482f7625cf70bfd01449ed2a94))

## [0.1.16](https://github.com/home-operations/tuppr/compare/0.1.15...0.1.16) (2026-05-04)


### Miscellaneous Chores

* release 0.1.16 ([6092c72](https://github.com/home-operations/tuppr/commit/6092c721b3e898b3462ef1023ed8d9827e9e36e2))

## [0.1.15](https://github.com/home-operations/tuppr/compare/0.1.14...0.1.15) (2026-05-04)


### Bug Fixes

* correct helm template for dashboard ([bcbbc84](https://github.com/home-operations/tuppr/commit/bcbbc84bcd83b3e26bbaae6faf16f19e93b391f5))


### Miscellaneous Chores

* **dashboard:** import the file as json ([d5b86a5](https://github.com/home-operations/tuppr/commit/d5b86a516b1d256657860cbe1ce81a9bfedc4209))

## [0.1.14](https://github.com/home-operations/tuppr/compare/0.1.13...0.1.14) (2026-05-04)


### Features

* add grafanadashboard ([6aaf23e](https://github.com/home-operations/tuppr/commit/6aaf23e2668d49034da218fb45435e88711452eb))


### Documentation

* simplify the contributors.md ([44d9078](https://github.com/home-operations/tuppr/commit/44d90787eccd2cf21c3b2f5354452da56d7ea4c8))

## [0.1.13](https://github.com/home-operations/tuppr/compare/0.1.12...0.1.13) (2026-05-04)


### Features

* add basic contributing/issues/PR template ([339015d](https://github.com/home-operations/tuppr/commit/339015d2e20ea6799b090ac70db2cc16076b46b8))
* **talosupgrade:** preserve any registry's install image across upgrades ([30c662c](https://github.com/home-operations/tuppr/commit/30c662cc69a9771aa34dd88fc72474c057a376ea))

## [0.1.12](https://github.com/home-operations/tuppr/compare/0.1.11...0.1.12) (2026-05-04)


### Features

* **deps:** update module google.golang.org/grpc (v1.80.0 → v1.81.0) ([#236](https://github.com/home-operations/tuppr/issues/236)) ([ff6be1c](https://github.com/home-operations/tuppr/commit/ff6be1c4f22d2c5c0940ef44c1d98618f08b42b8))
* improve metrics ([2413b78](https://github.com/home-operations/tuppr/commit/2413b780f7cc51999f1d41ae70681ea11daa1b92))


### Bug Fixes

* **talosupgrade:** preserve factory installer flavor across upgrades ([aaf1ea5](https://github.com/home-operations/tuppr/commit/aaf1ea5c43228839f7627b3c1b30e0cac73feec7))

## [0.1.11](https://github.com/home-operations/tuppr/compare/0.1.10...0.1.11) (2026-05-01)


### Features

* **deps:** update module sigs.k8s.io/controller-runtime (v0.23.3 → v0.24.0) ([#231](https://github.com/home-operations/tuppr/issues/231)) ([22ac172](https://github.com/home-operations/tuppr/commit/22ac172e92c55cdea6853c4903c6c055740510ac))
* **kubernetesupgrade:** allow private registry for component images via spec.kubernetes.imageRepository ([68bba9e](https://github.com/home-operations/tuppr/commit/68bba9e9aeab9c8586849c0f17b5677f48a4af70))
* **talosupgrade:** allow per-node factory URL override via tuppr.home-operations.com/factory-url annotation ([8154539](https://github.com/home-operations/tuppr/commit/81545397ccf17e2e6ceea326f4a37b53ba745c2a))
* **talosupgrade:** auto-detect schematic from ([ef2a5fa](https://github.com/home-operations/tuppr/commit/ef2a5fa8f2281e04251695fb72cba6c00577bfdc))
* **talosupgrade:** pre/post-upgrade hooks via spec.hooks ([9982679](https://github.com/home-operations/tuppr/commit/9982679db0e66d7b84e59c817fbeba529b81042b))


### Bug Fixes

* **kubernetesupgrade:** inject hostAliases for controlPlane endpoint hostname ([9fe8f47](https://github.com/home-operations/tuppr/commit/9fe8f47c2110780776aeb80fd93fcb5d1384e91d))


### Documentation

* update readme ([51ab315](https://github.com/home-operations/tuppr/commit/51ab3158e6b176b29f8c734faf8adfecac56e3f1))


### Miscellaneous Chores

* remove deprecated functions usage ([ba649c0](https://github.com/home-operations/tuppr/commit/ba649c01315bf423420242bcb4d304abac6ce941))

## [0.1.10](https://github.com/home-operations/tuppr/compare/0.1.9...0.1.10) (2026-04-28)


### Bug Fixes

* **talosupgrade:** fix image patching ([cf58dee](https://github.com/home-operations/tuppr/commit/cf58deec79423dab444f9a2e3f0b445bf05703a3))

## [0.1.9](https://github.com/home-operations/tuppr/compare/0.1.8...0.1.9) (2026-04-27)


### Features

* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.12.7 → v1.13.0) ([#221](https://github.com/home-operations/tuppr/issues/221)) ([95e2e57](https://github.com/home-operations/tuppr/commit/95e2e57f1510b8a209b6c9cad8780556488beca4))


### Bug Fixes

* **deps:** update module github.com/onsi/ginkgo/v2 (v2.28.1 → v2.28.2) ([#217](https://github.com/home-operations/tuppr/issues/217)) ([17d7d90](https://github.com/home-operations/tuppr/commit/17d7d90d07c02a8b71783458049a23f7bb557932))
* **main:** show new version number after successful update ([#219](https://github.com/home-operations/tuppr/issues/219)) ([6629716](https://github.com/home-operations/tuppr/commit/6629716d72a04ee2d950ab622a79b64f8de0b485))

## [0.1.8](https://github.com/home-operations/tuppr/compare/0.1.7...0.1.8) (2026-04-25)


### ⚠ BREAKING CHANGES

* **github-action:** Update action googleapis/release-please-action (v4.4.1 → v5) ([#208](https://github.com/home-operations/tuppr/issues/208))

### Bug Fixes

* delete failed jobs and record out-of-band upgraded nodes ([32504cb](https://github.com/home-operations/tuppr/commit/32504cb02bf243e71c8083a3d65840c642a98594))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.12.6 → v1.12.7) ([#212](https://github.com/home-operations/tuppr/issues/212)) ([c42bd38](https://github.com/home-operations/tuppr/commit/c42bd384d081b84a278254a0fb32b17a94e3b03e))


### Miscellaneous Chores

* release 0.1.8 ([4ac25e5](https://github.com/home-operations/tuppr/commit/4ac25e5e35c8cf5c4fbc3d5a8b619029b30b9f07))


### Continuous Integration

* **github-action:** Update action googleapis/release-please-action (v4.4.1 → v5) ([#208](https://github.com/home-operations/tuppr/issues/208)) ([e43a99e](https://github.com/home-operations/tuppr/commit/e43a99e364560206ae5fd43c6109d4e852c1ef2c))

## [0.1.7](https://github.com/home-operations/tuppr/compare/0.1.6...0.1.7) (2026-04-21)


### Features

* record update history ([65d19e2](https://github.com/home-operations/tuppr/commit/65d19e21d6dbf3ca874b316bc93ff378a598e4a9))


### Bug Fixes

* use new imager approach for e2e bootstrap ([#190](https://github.com/home-operations/tuppr/issues/190)) ([4d637e2](https://github.com/home-operations/tuppr/commit/4d637e29d297146ce79bdf48b7ae70a8d41358f5))

## [0.1.6](https://github.com/home-operations/tuppr/compare/0.1.5...0.1.6) (2026-04-17)


### Features

* **deps:** update module github.com/netresearch/go-cron (v0.13.4 → v0.14.0) ([#205](https://github.com/home-operations/tuppr/issues/205)) ([519314c](https://github.com/home-operations/tuppr/commit/519314c5cd4ae57080d3739a8748ca11abb4059d))
* **talosupgrade:** add parallelism support for concurrent node upgrades ([#201](https://github.com/home-operations/tuppr/issues/201)) ([7b476f0](https://github.com/home-operations/tuppr/commit/7b476f0ae7bd24fa5701e24dc53626743da7e601))


### Bug Fixes

* **deps:** update kubernetes monorepo (v0.35.3 → v0.35.4) ([#203](https://github.com/home-operations/tuppr/issues/203)) ([16970c4](https://github.com/home-operations/tuppr/commit/16970c4adc7ebadcb04d62abaa83888cc1255e4b))

## [0.1.5](https://github.com/home-operations/tuppr/compare/0.1.4...0.1.5) (2026-04-11)


### Features

* **deps:** update module google.golang.org/grpc (v1.79.3 → v1.80.0) ([#193](https://github.com/home-operations/tuppr/issues/193)) ([e4b5bb3](https://github.com/home-operations/tuppr/commit/e4b5bb3987a0a2a9316f748e8c8f5fca49bc6db6))
* **talos:** sync machine.install.image in stored config after upgrade ([75b539a](https://github.com/home-operations/tuppr/commit/75b539a9e36a9d060baaf421c2cb263d51f84092))


### Bug Fixes

* **deps:** update module github.com/google/go-containerregistry (v0.21.4 → v0.21.5) ([#202](https://github.com/home-operations/tuppr/issues/202)) ([149de93](https://github.com/home-operations/tuppr/commit/149de938c44cf6ee69cdef97a7047467653dc0e3))
* **mise:** update tool helm (4.1.3 → 4.1.4) ([a049a31](https://github.com/home-operations/tuppr/commit/a049a31eee0085922277f90f754c7c2c48d04a49))


### Miscellaneous Chores

* refactor renovate workflow to use gh CLI commands ([54b0aba](https://github.com/home-operations/tuppr/commit/54b0aba6129854bb402f67ac3efde00c25e3f124))

## [0.1.4](https://github.com/home-operations/tuppr/compare/0.1.3...0.1.4) (2026-04-08)


### Features

* **deps:** update module github.com/google/cel-go (v0.27.0 → v0.28.0) ([#199](https://github.com/home-operations/tuppr/issues/199)) ([ff82096](https://github.com/home-operations/tuppr/commit/ff82096c2d8a59594ce959252fd36da16b990c0c))


### Bug Fixes

* **ci:** fix helm lint and pin version ([42f40a9](https://github.com/home-operations/tuppr/commit/42f40a997d950fbf301d0b02e602fcaafe7835c6))
* **deps:** update module github.com/google/go-containerregistry (v0.21.3 → v0.21.4) ([#198](https://github.com/home-operations/tuppr/issues/198)) ([013da09](https://github.com/home-operations/tuppr/commit/013da09e5feab50a2c29cd56e95f94ce97933301))
* **deps:** update module github.com/netresearch/go-cron (v0.13.1 → v0.13.4) ([#196](https://github.com/home-operations/tuppr/issues/196)) ([7fbfaab](https://github.com/home-operations/tuppr/commit/7fbfaabddf1bd6525e728ff92b3036fd5db8b1a8))
* **mise:** update tool go (1.26.1 → 1.26.2) ([66ba006](https://github.com/home-operations/tuppr/commit/66ba00674115ebf32dd4325771d39446a01f0ae1))


### Miscellaneous Chores

* **ci:** tidy up github actions ([3397887](https://github.com/home-operations/tuppr/commit/339788728cb7dbfe7f15159fd3fee52c7bd647a9))

## [0.1.3](https://github.com/home-operations/tuppr/compare/0.1.2...0.1.3) (2026-04-01)


### ⚠ BREAKING CHANGES

* **github-action:** Update action azure/setup-helm (v4.3.1 → v5.0.0) ([#191](https://github.com/home-operations/tuppr/issues/191))
* **github-action:** Update action actions/create-github-app-token (v2.2.2 → v3.0.0) ([#184](https://github.com/home-operations/tuppr/issues/184))
* **github-action:** Update action jdx/mise-action (v3.6.3 → v4.0.0) ([#183](https://github.com/home-operations/tuppr/issues/183))

### Features

* **deps:** update module github.com/open-policy-agent/cert-controller (v0.15.0 → v0.16.0) ([#181](https://github.com/home-operations/tuppr/issues/181)) ([f747a7f](https://github.com/home-operations/tuppr/commit/f747a7f869cfc2c2d000f0bd6283e56a09b37b99))


### Bug Fixes

* **deps:** update kubernetes packages (v0.35.2 → v0.35.3) ([#187](https://github.com/home-operations/tuppr/issues/187)) ([499e804](https://github.com/home-operations/tuppr/commit/499e804aad59ebcf78ecbb2a179ccafe88358a5b))
* **deps:** update module github.com/cosi-project/runtime (v1.14.0 → v1.14.1) ([#192](https://github.com/home-operations/tuppr/issues/192)) ([4289459](https://github.com/home-operations/tuppr/commit/4289459e14d53da7c64288a2cb82aefe81f32761))
* **deps:** update module github.com/google/go-containerregistry (v0.21.2 → v0.21.3) ([#185](https://github.com/home-operations/tuppr/issues/185)) ([831fe23](https://github.com/home-operations/tuppr/commit/831fe233e328ae0573a701e4fc56e68370643de6))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.12.5 → v1.12.6) ([#188](https://github.com/home-operations/tuppr/issues/188)) ([6d99117](https://github.com/home-operations/tuppr/commit/6d9911733eef801c9e5366990c2deebc400dd763))
* **deps:** update module google.golang.org/grpc (v1.79.2 → v1.79.3) ([#186](https://github.com/home-operations/tuppr/issues/186)) ([7c91009](https://github.com/home-operations/tuppr/commit/7c91009746f05d0c457d8e163de0f4b5c1c2ade5))


### Miscellaneous Chores

* **charts:** expose priorityClassName ([678d288](https://github.com/home-operations/tuppr/commit/678d288a405f122717a9903fd75dd992b096d964))
* **deps:** update k8s.io/utils digest (b8788ab → 28399d8) ([#189](https://github.com/home-operations/tuppr/issues/189)) ([584968f](https://github.com/home-operations/tuppr/commit/584968f07de565de35855315aad7731227df6f53))
* release 0.1.3 ([9259009](https://github.com/home-operations/tuppr/commit/925900965c667883a67df5fce6b40635a222cf3a))


### Continuous Integration

* **github-action:** Update action actions/create-github-app-token (v2.2.2 → v3.0.0) ([#184](https://github.com/home-operations/tuppr/issues/184)) ([ec9b3da](https://github.com/home-operations/tuppr/commit/ec9b3da1295be08b0a1157c4ce842b2849891c22))
* **github-action:** Update action azure/setup-helm (v4.3.1 → v5.0.0) ([#191](https://github.com/home-operations/tuppr/issues/191)) ([23b760a](https://github.com/home-operations/tuppr/commit/23b760a3d62227ef991f3ff7bb58172bcec2e244))
* **github-action:** Update action jdx/mise-action (v3.6.3 → v4.0.0) ([#183](https://github.com/home-operations/tuppr/issues/183)) ([a3253db](https://github.com/home-operations/tuppr/commit/a3253dba881d9ee0aa2126d6d61b86b7de6ddcdd))

## [0.1.2](https://github.com/home-operations/tuppr/compare/0.1.1...0.1.2) (2026-03-12)


### Bug Fixes

* **controller:** reset observedGeneration on job failure to allow retry ([#178](https://github.com/home-operations/tuppr/issues/178)) ([5e4ef5b](https://github.com/home-operations/tuppr/commit/5e4ef5b81ce47539b36ef57a7a245af3d93e15be))

## [0.1.1](https://github.com/home-operations/tuppr/compare/0.1.0...0.1.1) (2026-03-09)


### Bug Fixes

* **helm:** add missing brackets in prometheus rule template ([#177](https://github.com/home-operations/tuppr/issues/177)) ([b12bcb6](https://github.com/home-operations/tuppr/commit/b12bcb6b267dff00f25352bf8e920b5ae6241c45))


### Miscellaneous Chores

* change draft configuration to draft-pull-request ([238b2fb](https://github.com/home-operations/tuppr/commit/238b2fb105da5f17e06d0f74255587a840073926))

## [0.1.0](https://github.com/home-operations/tuppr/compare/0.0.80...0.1.0) (2026-03-09)


### ⚠ BREAKING CHANGES

* **github-action:** Update action docker/build-push-action (v6.19.2 → v7.0.0) ([#170](https://github.com/home-operations/tuppr/issues/170))
* **github-action:** Update action docker/metadata-action (v5.10.0 → v6.0.0) ([#169](https://github.com/home-operations/tuppr/issues/169))
* **github-action:** Update action docker/setup-buildx-action (v3.12.0 → v4.0.0) ([#166](https://github.com/home-operations/tuppr/issues/166))
* **github-action:** Update action docker/login-action (v3.7.0 → v4.0.0) ([#161](https://github.com/home-operations/tuppr/issues/161))

### Features

* **monitoring:** add prometheus rule to helm charts to alert failed upgrade ([#163](https://github.com/home-operations/tuppr/issues/163)) ([7cccece](https://github.com/home-operations/tuppr/commit/7cccece5e302335743b59a4d42276a697e362659))


### Bug Fixes

* **deps:** update module github.com/netresearch/go-cron (v0.13.0 → v0.13.1) ([#173](https://github.com/home-operations/tuppr/issues/173)) ([928f4c6](https://github.com/home-operations/tuppr/commit/928f4c6148cbc046686dd30db9291d153aba36ce))
* **deps:** update module github.com/siderolabs/talos/pkg/machinery (v1.12.4 → v1.12.5) ([#174](https://github.com/home-operations/tuppr/issues/174)) ([47c3bf9](https://github.com/home-operations/tuppr/commit/47c3bf979c6c26a570107a503e68b846a273b67f))
* **deps:** update module google.golang.org/grpc (v1.79.1 → v1.79.2) ([#171](https://github.com/home-operations/tuppr/issues/171)) ([d218224](https://github.com/home-operations/tuppr/commit/d21822432ba2a56806e7c529521e685ef5822cdb))
* **deps:** update module sigs.k8s.io/controller-runtime (v0.23.1 → v0.23.2) ([#167](https://github.com/home-operations/tuppr/issues/167)) ([6a812d8](https://github.com/home-operations/tuppr/commit/6a812d837659badbb8dfa23d68bda148e5958488))
* **deps:** update module sigs.k8s.io/controller-runtime (v0.23.2 → v0.23.3) ([#168](https://github.com/home-operations/tuppr/issues/168)) ([b9a876a](https://github.com/home-operations/tuppr/commit/b9a876a68ecf86a9c647ef496fafcd3f97bede41))
* **metrics:** replace numeric phase encoding with state-set gauge pattern ([69f3940](https://github.com/home-operations/tuppr/commit/69f39402b911c0e7081fca8e29a10c83fa4c3068))
* **metrics:** replace numeric phase encoding with state-set gauge pattern ([#172](https://github.com/home-operations/tuppr/issues/172)) ([67a72ee](https://github.com/home-operations/tuppr/commit/67a72ee1a11b50ab0b0bb4a8c0ec14edbfa71c7c))
* **mise:** update tool go (1.26.0 → 1.26.1) ([8da7632](https://github.com/home-operations/tuppr/commit/8da7632b67b1dcaba41d395a110e9470394a5d50))


### Miscellaneous Chores

* set release please PRs to draft ([1119902](https://github.com/home-operations/tuppr/commit/11199023672cb4fb3d3a41d8d6bfb559617f6c7d))


### Continuous Integration

* **github-action:** Update action docker/build-push-action (v6.19.2 → v7.0.0) ([#170](https://github.com/home-operations/tuppr/issues/170)) ([75054f8](https://github.com/home-operations/tuppr/commit/75054f873e0d497ef6fb28dad2bc9b3bd90bd95c))
* **github-action:** Update action docker/login-action (v3.7.0 → v4.0.0) ([#161](https://github.com/home-operations/tuppr/issues/161)) ([c51a0df](https://github.com/home-operations/tuppr/commit/c51a0df6f0670a5438da03146229148440711c9e))
* **github-action:** Update action docker/metadata-action (v5.10.0 → v6.0.0) ([#169](https://github.com/home-operations/tuppr/issues/169)) ([6833297](https://github.com/home-operations/tuppr/commit/683329738aec5b274543c231c7b91191113c0f42))
* **github-action:** Update action docker/setup-buildx-action (v3.12.0 → v4.0.0) ([#166](https://github.com/home-operations/tuppr/issues/166)) ([9f1c9f9](https://github.com/home-operations/tuppr/commit/9f1c9f9ef63657793b0feb66d87affeee073bf69))

## [0.0.80](https://github.com/home-operations/tuppr/compare/0.0.79...0.0.80) (2026-03-03)


### Bug Fixes

* **deps:** update module github.com/google/go-containerregistry (v0.21.1 → v0.21.2) ([#153](https://github.com/home-operations/tuppr/issues/153)) ([c26aca4](https://github.com/home-operations/tuppr/commit/c26aca4729dd545a6524501878b182d2c2177dd2))
* **metrics:** record previously unused job metrics and clean up on deletion ([#160](https://github.com/home-operations/tuppr/issues/160)) ([1875c37](https://github.com/home-operations/tuppr/commit/1875c373c099b7edcb7088efe20dd2ae51b6b347))
* **release-please:** always update pr with the latest changes ([5f4ff63](https://github.com/home-operations/tuppr/commit/5f4ff630c25ca67d5111c9f059b62c6df9cb8772))


### Miscellaneous Chores

* add workflow_dispatch trigger to release workflow ([9751b8a](https://github.com/home-operations/tuppr/commit/9751b8ac155cf5ec3f3759266b54c6bc1b90c4cf))
* **release-please:** include a bunch of sections for now ([405264f](https://github.com/home-operations/tuppr/commit/405264f3bab1cfaa8f5e0f00258d7b62bf996f6f))


### Code Refactoring

* **jobs:** move duplication into a single package ([#154](https://github.com/home-operations/tuppr/issues/154)) ([dd14644](https://github.com/home-operations/tuppr/commit/dd14644391c0893b534872d7380806ebd9802f60))
* make upgrader follow the same architecture ([#156](https://github.com/home-operations/tuppr/issues/156)) ([3e5a6b2](https://github.com/home-operations/tuppr/commit/3e5a6b243a3ebaa4c8a61e302004a59969e29590))

## [0.0.79](https://github.com/home-operations/tuppr/compare/0.0.78...0.0.79) (2026-03-02)


### Bug Fixes

* use github app token to create a new tag to fix ga loop protection ([#151](https://github.com/home-operations/tuppr/issues/151)) ([c264c4a](https://github.com/home-operations/tuppr/commit/c264c4a8b76b97b679d1df2fb8fac7142cb06c4a))

## [0.0.78](https://github.com/home-operations/tuppr/compare/0.0.77...0.0.78) (2026-03-02)


### Bug Fixes

* handle correctly maintenance window when not all node are updated ([#148](https://github.com/home-operations/tuppr/issues/148)) ([8cf89a7](https://github.com/home-operations/tuppr/commit/8cf89a7ef01e1ddba32e428c3962098bdced4bb1))

## [0.0.77](https://github.com/home-operations/tuppr/compare/v0.0.76...0.0.77) (2026-03-02)


### Bug Fixes

* **release:** exclude v from release tag ([#146](https://github.com/home-operations/tuppr/issues/146)) ([12f39ba](https://github.com/home-operations/tuppr/commit/12f39ba6b177fa6839f386c239987f2d87c0bd5c))

## [0.0.76](https://github.com/home-operations/tuppr/compare/0.0.75...v0.0.76) (2026-03-02)


### Features

* **release:** use release-please ([#143](https://github.com/home-operations/tuppr/issues/143)) ([a9af0aa](https://github.com/home-operations/tuppr/commit/a9af0aa8814490669dcc519b1c86a278f50c598b))


### Bug Fixes

* (hopefully) stop e2e test dns flakes ([#144](https://github.com/home-operations/tuppr/issues/144)) ([8b6ec55](https://github.com/home-operations/tuppr/commit/8b6ec5558393c7532ea849d584513ed4dbddd34e))
* **crds:** remove duplicated enum for kubernetes upgrade job phase ([#141](https://github.com/home-operations/tuppr/issues/141)) ([2f62f50](https://github.com/home-operations/tuppr/commit/2f62f502c3b6c272089033e2990498d373ecd8c0))
* **kubeupgrade:** continue to next node after partial job success ([#142](https://github.com/home-operations/tuppr/issues/142)) ([367d108](https://github.com/home-operations/tuppr/commit/367d108999b21422f2058c14afe7c2da6e4aa7df))
* tofu flag ordering in e2e cleanup ([f19bcae](https://github.com/home-operations/tuppr/commit/f19bcae320371b3e4bdf04598101376315a1d0a7))
