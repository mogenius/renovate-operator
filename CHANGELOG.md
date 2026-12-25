# Changelog

## [7.3.0](https://github.com/mogenius/renovate-operator/compare/7.2.0...7.3.0) (2026-12-25)


### Features

* **chart:** aggregate read access to the CRDs into view, edit and admin ([22a79f0](https://github.com/mogenius/renovate-operator/commit/22a79f0cffe5adf8f18d883827dad28588d85231))
* **chart:** aggregate write access to the CRDs into edit and admin ([db1c451](https://github.com/mogenius/renovate-operator/commit/db1c451f6789efcda7ea7ecf966ad7ada8231da8))
* **operator:** add initContainers support to RenovateJobSpec ([7123733](https://github.com/mogenius/renovate-operator/commit/7123733dfac919010496600fcd137c61de44e1ac)), refs [#738](https://github.com/mogenius/renovate-operator/issues/738)
* **ui:** match job names in the dashboard search ([#923](https://github.com/mogenius/renovate-operator/issues/923)) ([8bdbb80](https://github.com/mogenius/renovate-operator/commit/8bdbb8098539db65b061b640e6913fb83d20ff8f))
* **ui:** print multi-line log values such as stack traces line by line ([bcaf1a9](https://github.com/mogenius/renovate-operator/commit/bcaf1a9c0fc08e516bceab4846181a9b63e63357))
* **webhook:** trigger a run when a check suite succeeds on a Renovate branch ([d7b6798](https://github.com/mogenius/renovate-operator/commit/d7b6798c1cc904ed5721768f8f094a8145957d0b)), refs [#891](https://github.com/mogenius/renovate-operator/issues/891)


### Bug Fixes

* **deps:** update aws-sdk-go-v2 ([a918f96](https://github.com/mogenius/renovate-operator/commit/a918f961448dd7d7425adf30388ba6a8641eb8a2))
* **deps:** update go module directive to v1.27.5 ([13808d8](https://github.com/mogenius/renovate-operator/commit/13808d8bd1357398cf80ec6bcf9e5868505af3c5))
* **deps:** update module github.com/netresearch/go-cron to v0.20.0 ([a965e47](https://github.com/mogenius/renovate-operator/commit/a965e470d872cda1adbadf567aae43ba3ad7d3bd))
* **deps:** update module github.com/valkey-io/valkey-go to v1.0.81 ([625e61e](https://github.com/mogenius/renovate-operator/commit/625e61e6d638d893e4dd07e71ee4c60ee434a294))
* **deps:** update node.js to v26.15.1 ([c7eb92e](https://github.com/mogenius/renovate-operator/commit/c7eb92e9cb6ba8a80d2aa5f1a080359213be501a))
* **deps:** update registry.k8s.io/kubectl docker tag to v1.38.0 ([4270752](https://github.com/mogenius/renovate-operator/commit/4270752286fbcc2ce2a216341f3c1a1adcd93609))
* **operator:** reject clashing initContainer names at apply time ([#939](https://github.com/mogenius/renovate-operator/issues/939)) ([abbc1be](https://github.com/mogenius/renovate-operator/commit/abbc1bec8e60ae3124dc871c04ae45c842f7637e))
* **webhook:** don't count a failed credential check as a bad signature ([8890e66](https://github.com/mogenius/renovate-operator/commit/8890e6692af23b7c1bb3c905e6dbc68333921d38))
* **webhook:** let a credential mismatch win over a failed check ([2a7df78](https://github.com/mogenius/renovate-operator/commit/2a7df78db5fb44a89c1941eabe40f0b91c1a1fea))
* **webhook:** serve unified-host webhooks under the base path ([4ace262](https://github.com/mogenius/renovate-operator/commit/4ace2629184cd37f99a51df54c2a4e6c2784f3f6)), refs [#904](https://github.com/mogenius/renovate-operator/issues/904)

## [7.2.0](https://github.com/mogenius/renovate-operator/compare/7.1.0...7.2.0) (2026-12-10)


### Features

* **webhook:** trigger runs on default-branch pushes for all providers ([df2c81e](https://github.com/mogenius/renovate-operator/commit/df2c81e57b6d8ad142f2b9b6821b1e08c82aa157))
* **webhook:** trigger runs on GitHub pushes to the default branch ([d5156c6](https://github.com/mogenius/renovate-operator/commit/d5156c6c94e6943d7f6c00d26adad0f267eab5da)), closes [#857](https://github.com/mogenius/renovate-operator/issues/857)


### Bug Fixes

* **deps:** update golang docker tag to v1.27.5 ([7d285d3](https://github.com/mogenius/renovate-operator/commit/7d285d3f1fbcac543c1ac8280a715d8521420c17))
* **deps:** update helm release valkey to v1.1.1 ([ecbaa0a](https://github.com/mogenius/renovate-operator/commit/ecbaa0ad4d11d0328bf9c733a6ba3772cd6e5466))
* **deps:** update kubernetes monorepo to v0.37.4 ([f4e0ec7](https://github.com/mogenius/renovate-operator/commit/f4e0ec78abc3bf59c2e635f480435d71bd3f03ec))
* **deps:** update node.js to v26.15.0 ([79e5d94](https://github.com/mogenius/renovate-operator/commit/79e5d94101ecbce21b2da4d99a8ff57357e94e0b))
* **deps:** update registry.k8s.io/kubectl docker tag to v1.37.4 ([b85baeb](https://github.com/mogenius/renovate-operator/commit/b85baeb20d10a6865f170a620e9c4c03e838fcae))
* **webhook:** ignore empty tokens and use constant time comparison ([a2c8230](https://github.com/mogenius/renovate-operator/commit/a2c82302bc2a961a7a2323e05b5a96193582b952))
* **webhook:** only resolve jobs of the endpoint's provider for every event ([912f946](https://github.com/mogenius/renovate-operator/commit/912f9467d46b82df10259d2773d173dade620b8e))
* **webhook:** queue a follow-up run for a trigger that arrives mid-run ([f6dd412](https://github.com/mogenius/renovate-operator/commit/f6dd4125b344abe750e34c2efbb2ce32d7ad609f))

## [7.1.0](https://github.com/mogenius/renovate-operator/compare/7.0.0...7.1.0) (2026-12-07)


### Features

* add openshift mode that leaves pod user/group ids to the platform ([940ce57](https://github.com/mogenius/renovate-operator/commit/940ce57ea9506ed49f74de63323c35d329d468c6)), closes [#799](https://github.com/mogenius/renovate-operator/issues/799)
* **github-app:** share installation tokens as host rules ([c37236d](https://github.com/mogenius/renovate-operator/commit/c37236dbdcc9f51bacc3430e84a9ad97ac7e96d8))
* **operator:** add imagePullPolicy to RenovateJob spec ([c2bf6f8](https://github.com/mogenius/renovate-operator/commit/c2bf6f84ce16b8460648a4286147d21334db70c1)), closes [#848](https://github.com/mogenius/renovate-operator/issues/848)
* **parser:** surface abandoned dependencies without debug logs ([2c1d533](https://github.com/mogenius/renovate-operator/commit/2c1d533d3c6be3af2a6139bb79a473249c0bb5f3))
* **webhook:** make the triggering platform events configurable ([44d5356](https://github.com/mogenius/renovate-operator/commit/44d53567e8e5b4903647cff0b87997a4b784913f))
* **webhook:** rotate the webhook auth token automatically on secret change ([1d595b9](https://github.com/mogenius/renovate-operator/commit/1d595b9c717f4321b1288b08d1ce4b91cb453546)), closes [#518](https://github.com/mogenius/renovate-operator/issues/518)
* **webhook:** rotate the webhook auth token via an annotation ([b16262b](https://github.com/mogenius/renovate-operator/commit/b16262bc2811cd8a48a9002c37182bfe7f087c18)), closes [#518](https://github.com/mogenius/renovate-operator/issues/518)


### Bug Fixes

* **deps:** update go module directive to v1.27.4 ([339cfa1](https://github.com/mogenius/renovate-operator/commit/339cfa1331aec4ac9a9fbd3ab20bc385aad5e303))
* **deps:** update helm release valkey to v1.1.0 ([faaff97](https://github.com/mogenius/renovate-operator/commit/faaff9763660b7291186f9be6188dd4babd0b3ba))
* **deps:** update kubernetes monorepo to v0.37.3 ([5a09406](https://github.com/mogenius/renovate-operator/commit/5a09406842fbec314cc24e0e4d29b41005b482fe))
* **deps:** update module github.com/aws/aws-sdk-go-v2 to v1.49.0 ([d924012](https://github.com/mogenius/renovate-operator/commit/d924012d0badac2dddae64942810e47f1c1b76e1))
* **deps:** update module github.com/aws/aws-sdk-go-v2/config to v1.33.26 ([aabef5d](https://github.com/mogenius/renovate-operator/commit/aabef5d3d815e6548bbbe9336804c10d8a5f3124))
* **deps:** update module github.com/aws/aws-sdk-go-v2/credentials to v1.21.7 ([6351e94](https://github.com/mogenius/renovate-operator/commit/6351e942cb179b2e2fa0112aa38860edb304dfcc))
* **deps:** update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.117.1 ([4c24dd4](https://github.com/mogenius/renovate-operator/commit/4c24dd42bc6f09cec6a1586c03977cd6dac6361d))
* **deps:** update module github.com/coreos/go-oidc/v3 to v3.22.0 ([e28feed](https://github.com/mogenius/renovate-operator/commit/e28feedb00d1104bb6325b55d06b4482d2ac1e9a))
* **deps:** update module github.com/golang-jwt/jwt/v5 to v5.4.0 ([d4efca1](https://github.com/mogenius/renovate-operator/commit/d4efca1c69bc5e6545d8c8ab89d6fd5f5443eb93))
* **deps:** update node.js to v26.14.0 ([69bbd67](https://github.com/mogenius/renovate-operator/commit/69bbd67a81492a80641049f8f2fe2084b443ccda))
* **deps:** update opentelemetry ([6cc92d5](https://github.com/mogenius/renovate-operator/commit/6cc92d555ef0b65262623a519d2eb15fc74fbefb))
* **operator:** redirect base path without trailing slash ([4274089](https://github.com/mogenius/renovate-operator/commit/42740894ce7c21f4fbbb219bb7d34627fd802b86)), closes [#889](https://github.com/mogenius/renovate-operator/issues/889)
* use resource uid and version instead of token hash ([5802f38](https://github.com/mogenius/renovate-operator/commit/5802f38f47978368d53300da25361e01202565be))
* **webhook:** read the auth token hash from authentication.secretRef ([c010713](https://github.com/mogenius/renovate-operator/commit/c0107133b835c30da35b4aef3ce0cc0e43476d0e))

## [7.0.0](https://github.com/mogenius/renovate-operator/compare/6.10.0...7.0.0) (2026-11-25)


### ⚠ BREAKING CHANGES

* **auth:** spec.allowedGroups no longer exists. The API server drops it from stored objects on their next write, and jobs that relied on it are hidden in the UI until they set access.adminGroups instead. Installs that set auth.defaultAllowedGroups are rejected by the values schema. Use authorization.defaults.adminGroups instead
* **chart:** the deprecated valkey.existingSecret and valkey.existingSecretKey values have been removed. Installations that provide the Valkey connection URL through these keys must switch to externalKeyValueStore.existingSecret.name (the secret name) and externalKeyValueStore.existingSecret.urlKey (the key holding the URL). The chart now refuses to render while either removed key is set, so the operator cannot silently lose its Valkey connection. Example migration: valkey.existingSecret: my-secret / valkey.existingSecretKey: valkey-url becomes externalKeyValueStore.existingSecret.name: my-secret / externalKeyValueStore.existingSecret.urlKey: valkey-url.
* **chart:** only affects installations with the bundled Valkey subchart enabled (valkey.enabled: true). The subchart's values changed in v1.0.0; migrate any valkey.* overrides following https://github.com/valkey-io/valkey-helm/blob/main/valkey/UPGRADE.md and do not upgrade with --reuse-values.

### Features

* **auth:** remove deprecated allowedGroups access settings ([9c0db8e](https://github.com/mogenius/renovate-operator/commit/9c0db8ed41e036d3d25b7ca5fa8e6378e508edcf))
* **chart:** remove deprecated valkey.existingSecret values ([4ca431c](https://github.com/mogenius/renovate-operator/commit/4ca431c0b68e2e94427ebce00db13022d79dda9b))
* **chart:** update bundled valkey subchart to v1.0.0 ([10ccd02](https://github.com/mogenius/renovate-operator/commit/10ccd023db7ecfa3ea92328dfdf5e5bc9e30f8c1))


### Bug Fixes

* **deps:** update module github.com/alicebob/miniredis/v2 to v2.41.0 ([abf306b](https://github.com/mogenius/renovate-operator/commit/abf306b40a7178e0f094e1bbde87604b81f84817))
* **deps:** update module github.com/aws/aws-sdk-go-v2/config to v1.33.21 ([37e8125](https://github.com/mogenius/renovate-operator/commit/37e8125a9c121543acf773e6ba5c3a622b065b5a))
* **deps:** update module github.com/aws/aws-sdk-go-v2/credentials to v1.21.3 ([e631520](https://github.com/mogenius/renovate-operator/commit/e631520a6ce80c93aa4f9c85ee0b51bbd8d72611))
* **deps:** update module github.com/valkey-io/valkey-go to v1.0.80 ([1fbed7c](https://github.com/mogenius/renovate-operator/commit/1fbed7c5f2d136a095f2a9dad59b673870b78eb3))
* **deps:** update registry.k8s.io/kubectl docker tag to v1.37.3 ([829f9d3](https://github.com/mogenius/renovate-operator/commit/829f9d3cbeb430e2de679b7d1490dfa81c2ae5ac))

## [6.10.0](https://github.com/mogenius/renovate-operator/compare/6.9.0...6.10.0) (2026-11-19)


### Features

* default PR footer to credit Renovate Operator ([9636645](https://github.com/mogenius/renovate-operator/commit/963664570e83d7d64aec6099be5eeed9fa993b62))
* surface abandoned dependencies from Renovate's abandonmentThreshold ([e677370](https://github.com/mogenius/renovate-operator/commit/e67737062c36fdd497d28503ff15759273a6a1d3))
* **ui:** support public OIDC clients (PKCE without client secret) ([e4d7955](https://github.com/mogenius/renovate-operator/commit/e4d79553b210a5493f0eab90fbf40b2740b3149f)), closes [#833](https://github.com/mogenius/renovate-operator/issues/833)
* **ui:** unify pointer and keyboard focus, add T shortcut ([854d16e](https://github.com/mogenius/renovate-operator/commit/854d16e05638bf737b6d5e638a4576e7c0da53fb))


### Bug Fixes

* **deps:** update module github.com/aws/aws-sdk-go-v2/* ([29f26ae](https://github.com/mogenius/renovate-operator/commit/29f26ae9f551d53d1fbe0fa7c3356a55f13c82d0))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.25.3 ([fee988e](https://github.com/mogenius/renovate-operator/commit/fee988e1abe5b09d302b31e136766744d9e66ecc))
* **helm:** correct ListenerSet apiVersion  ([9080113](https://github.com/mogenius/renovate-operator/commit/90801139af18948adc6c9bcf9ef4c8c04b7dce3c))
* **helm:** enable leader election with a single replica ([13de005](https://github.com/mogenius/renovate-operator/commit/13de0059e12da8ee04204180c526621c47f4622b))
* **telemetry:** use otel.SetLoggerProvider instead of the deprecated log/global ([de74f48](https://github.com/mogenius/renovate-operator/commit/de74f48b3b0ed7fe2e328ec8e346ede1ba5da16d))
* **ui:** mobile badges are no longer getting squashed on mobile view ([9999a29](https://github.com/mogenius/renovate-operator/commit/9999a29ffccd93903082fd480f309f2343f1f8db))
* **ui:** stop serving stale vendored assets after an upgrade ([1118272](https://github.com/mogenius/renovate-operator/commit/1118272934338bf03a78a7a28ce7d2ef75d4ff9e))

## [6.9.0](https://github.com/mogenius/renovate-operator/compare/6.8.0...6.9.0) (2026-11-13)


### Features

* **operator:** make the UI session duration configurable ([f76d24d](https://github.com/mogenius/renovate-operator/commit/f76d24da70d01ddd912de48c0e533118254fc4e2))
* **ui:** add floating tooltip component and replace native title attributes ([ac8a1ac](https://github.com/mogenius/renovate-operator/commit/ac8a1ac420945543a92c2a4c37ccdda48c83a638))
* **ui:** bulk toggles only flip from a uniform state ([8070420](https://github.com/mogenius/renovate-operator/commit/8070420b4c6e045a34af7de6136d98d2be537b6f))
* **webhook:** schedule every project of a job with /schedule?all=true ([8b681fe](https://github.com/mogenius/renovate-operator/commit/8b681fe551593f9cd864c067b2799bdc6bb1d139))


### Bug Fixes

* **deps:** update aws-sdk-go-v2 monorepo ([4f8467f](https://github.com/mogenius/renovate-operator/commit/4f8467f5bbb9e93a42dfa08717e9fb8a91fd7047))
* **deps:** update aws-sdk-go-v2 monorepo ([af68809](https://github.com/mogenius/renovate-operator/commit/af688092fabb0c0a5924f18933356bbb67aba759))
* **deps:** update golang docker tag to v1.27.4 ([31f1104](https://github.com/mogenius/renovate-operator/commit/31f1104d0c2edfa5e3bbb0f814ba1e738f45c264))
* **deps:** update module golang.org/x/oauth2 to v0.38.0 ([f751562](https://github.com/mogenius/renovate-operator/commit/f7515624d3719727dd72770101c5ea9ebab71a0e))
* **deps:** update node.js to v26.13.1 ([f2dc5fe](https://github.com/mogenius/renovate-operator/commit/f2dc5fef13e8a09c8ddd4abcc7fc65083c408c3a))
* **operator:** end the discovered repositories output with a newline ([c5f05df](https://github.com/mogenius/renovate-operator/commit/c5f05df767f6ad622193ddb1c99fca1f5172d0ad))
* **ui:** let truncated tooltip triggers shrink inside flex rows ([584660c](https://github.com/mogenius/renovate-operator/commit/584660c0f2c0dfd28e64e01aa3cd3f7168345623))
* **ui:** preserve empty log-level filter and avoid scroll jumps ([9bbab6d](https://github.com/mogenius/renovate-operator/commit/9bbab6de4dbb98ec2764056f391b0b6f55a16df7))

## [6.8.0](https://github.com/mogenius/renovate-operator/compare/6.7.0...6.8.0) (2026-11-04)


### Features

* **actions:** publish combined crds to the github release ([6c23da2](https://github.com/mogenius/renovate-operator/commit/6c23da23c1ca1c4c1b3c51d8fa88aec45f896d91))
* add baseBranch and dryRun per-run execution options([#735](https://github.com/mogenius/renovate-operator/issues/735)) ([a518454](https://github.com/mogenius/renovate-operator/commit/a51845428d3c58ef5996c3fdffc5b6e4dd04f257))
* **auth:** add in-memory session store and reject oversized session cookies ([f42b9f2](https://github.com/mogenius/renovate-operator/commit/f42b9f23771e6457a79cd4ee555d21e27457ce53)), closes [#745](https://github.com/mogenius/renovate-operator/issues/745)
* bound retention and minimise personal data for GDPR compliance ([703effe](https://github.com/mogenius/renovate-operator/commit/703effe62ff12631f0aa8afd0024358a1bce4a71))
* **chart:** make S3 credential secret key names configurable ([e66348b](https://github.com/mogenius/renovate-operator/commit/e66348b4f37fd5e65028d9b1d8064ccc1f717326))
* rework readiness and liveness, add helm value for disabling those probes ([4585555](https://github.com/mogenius/renovate-operator/commit/4585555160ae702bfa51a9bc56aa3278fbf17fdd))
* **ui:** add a check-all toggle to the log level filter ([6a75674](https://github.com/mogenius/renovate-operator/commit/6a7567431e7ffc85b17c72dbd1e45f9da0da9a83)), closes [#769](https://github.com/mogenius/renovate-operator/issues/769)


### Bug Fixes

* **chart:** grant delete on secrets for redis url secret ownership ([25ad4ca](https://github.com/mogenius/renovate-operator/commit/25ad4caa9100f48cec41fd0368c4f81a88e07f47)), closes [#770](https://github.com/mogenius/renovate-operator/issues/770)
* **controller:** don't fail a project the orphan check sees too early ([689d324](https://github.com/mogenius/renovate-operator/commit/689d324b98e31d6153939b26c63f93c0b66333e6))
* **deps:** update aws-sdk-go-v2 monorepo ([0997265](https://github.com/mogenius/renovate-operator/commit/09972653ec113642b38202c229b67874dc1e4db5))
* **deps:** update kubernetes monorepo to v0.37.2 ([f81d07d](https://github.com/mogenius/renovate-operator/commit/f81d07db493acd3ec29fa40c83911ec521ec30d3))
* **deps:** update module github.com/netresearch/go-cron to v0.18.0 ([e54c80f](https://github.com/mogenius/renovate-operator/commit/e54c80f2fcedd5ce711188485917ff2e2e023f09))
* **deps:** update module github.com/netresearch/go-cron to v0.19.0 ([306909a](https://github.com/mogenius/renovate-operator/commit/306909a6e7390ca0be1563603c9aaa47fdfdcf61))
* **deps:** update node.js to v26.13.0 ([8f261eb](https://github.com/mogenius/renovate-operator/commit/8f261eb87730b550e89193d82bf557e764473296))
* **manager:** keep batched status updates going past a single project ([50b0416](https://github.com/mogenius/renovate-operator/commit/50b0416b9d1b75b90c022d52adea6a252cd0bfa9))
* **manager:** remove no longer needed locking of job interactions ([056991d](https://github.com/mogenius/renovate-operator/commit/056991d8b84e90698a59ec0d68a4aba6790be0a1))
* **parser:** do not report user-edited branches as updated PRs ([102dda3](https://github.com/mogenius/renovate-operator/commit/102dda32006ba1b648d74a7d583145ddb7bf3599))
* **parser:** read PR title from Renovate's Creating PR log line ([3823780](https://github.com/mogenius/renovate-operator/commit/3823780ff68b75040650f673b52eb31022dcc460))
* **webhook:** keep processing a delivery after its sender hangs up ([d76d919](https://github.com/mogenius/renovate-operator/commit/d76d919cbcbdd544feaac36770cbfc8d5a3a7cbe))
* **webhook:** report why a credential check failed ([9664075](https://github.com/mogenius/renovate-operator/commit/966407511435ae85bb028513f5324558f78d81b8))


### Performance Improvements

* **ui:** render only the projects near the viewport on large jobs ([ade8b0c](https://github.com/mogenius/renovate-operator/commit/ade8b0ce3e8c42d8563c93170f98ef8c8dbf0227))

## [6.7.0](https://github.com/mogenius/renovate-operator/compare/6.6.0...6.7.0) (2026-10-28)


### Features

* add GitHubAppInstallationSet to generate a RenovateJob per installation ([a2634c5](https://github.com/mogenius/renovate-operator/commit/a2634c5bf0962e8dbd0098c49d07995b2cc9ad6a)), closes [#516](https://github.com/mogenius/renovate-operator/issues/516)


### Bug Fixes

* **deps:** update aws-sdk-go-v2 monorepo ([632065a](https://github.com/mogenius/renovate-operator/commit/632065aa3643e04f0e5d401995204472ffad15f5))
* **deps:** update go module directive to v1.27.3 ([b6def87](https://github.com/mogenius/renovate-operator/commit/b6def877dee0c2c5e1a042f566243e04e90ee30c))
* **deps:** update helm release valkey to v0.12.1 ([5282bb0](https://github.com/mogenius/renovate-operator/commit/5282bb0730a3f6d00351eae8280af7f63ce8db74))
* **deps:** update module github.com/netresearch/go-cron to v0.17.0 ([5efdc16](https://github.com/mogenius/renovate-operator/commit/5efdc167ff0cc4698b3fb1d5bca7e6d26373a6ba))
* **deps:** update node.js to v26 ([dba95d8](https://github.com/mogenius/renovate-operator/commit/dba95d8648bc5e430c5ecb853ad5b358dfc81185))
* **deps:** update registry.k8s.io/kubectl docker tag to v1.37.2 ([efb7660](https://github.com/mogenius/renovate-operator/commit/efb7660fcb3627b85348ff39e873162f53784eee))

## [6.6.0](https://github.com/mogenius/renovate-operator/compare/6.5.1...6.6.0) (2026-10-22)


### Features

* **ui:** suspend and resume every RenovateJob at once from the toolbar ([#733](https://github.com/mogenius/renovate-operator/issues/733)) ([bc4fe19](https://github.com/mogenius/renovate-operator/commit/bc4fe19f1f275b6ab36e2603649403399c7165e2))
* **webhook:** start discovery from GitHub repository lifecycle events ([47901ab](https://github.com/mogenius/renovate-operator/commit/47901ab09a477bcb485383466bdc8263f4b170be)), closes [#467](https://github.com/mogenius/renovate-operator/issues/467)


### Bug Fixes

* **dashboard:** correct the Overview stat panels ([#713](https://github.com/mogenius/renovate-operator/issues/713)) ([1bd0859](https://github.com/mogenius/renovate-operator/commit/1bd08599be29c7255100b89c771e87e268fe62af))
* **deps:** update golang docker tag to v1.27.3 ([659ed48](https://github.com/mogenius/renovate-operator/commit/659ed480f2a0e36cfc867043f60988d3d0cba618))
* **deps:** update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.114.4 ([d89fff7](https://github.com/mogenius/renovate-operator/commit/d89fff7ca9056e10ad437a9c545bdadbbd191f15))
* **deps:** update module github.com/valkey-io/valkey-go to v1.0.79 ([516d3e5](https://github.com/mogenius/renovate-operator/commit/516d3e5628d3d4ea4f60b8d31b03484c62077a91))
* **deps:** update node.js to v24.22.0 ([6d8048d](https://github.com/mogenius/renovate-operator/commit/6d8048d8f53e15d6ce1b5b956da7115be52e535b))
* **deps:** update node.js to v24.22.1 ([49fbd67](https://github.com/mogenius/renovate-operator/commit/49fbd672be5f1083fb6f513c9a768a7671e18e22))
* **deps:** update react monorepo to v19.3.1 ([5189dbd](https://github.com/mogenius/renovate-operator/commit/5189dbdb0b12fd747196f2aadbbaf5dedc97005f))

## [6.5.1](https://github.com/mogenius/renovate-operator/compare/6.5.0...6.5.1) (2026-10-12)


### Bug Fixes

* disable ClusterRenovateJobTemplate watch and RBAC when ownNamespaceOnly is true ([92381fb](https://github.com/mogenius/renovate-operator/commit/92381fb314d015cf669c714d6691ffd0cf8677df)), closes [#723](https://github.com/mogenius/renovate-operator/issues/723)
* refuse RenovateJobs referencing ClusterRenovateJobTemplate when cluster templates are disabled ([e09b207](https://github.com/mogenius/renovate-operator/commit/e09b2078feb56d3cf50d33a55ccdb1fe5656790f)), closes [#723](https://github.com/mogenius/renovate-operator/issues/723)

## [6.5.0](https://github.com/mogenius/renovate-operator/compare/6.4.0...6.5.0) (2026-10-12)


### Features

* **operator:** add spec.suspend to pause a RenovateJob ([a020090](https://github.com/mogenius/renovate-operator/commit/a020090a0304e2d7726940b9ad77933c7587cbfe))
* **ui:** let admins suspend and resume a RenovateJob from its card ([87e77e6](https://github.com/mogenius/renovate-operator/commit/87e77e6d8cf98ce1552107d5e72c106238f2206c))


### Bug Fixes

* **deps:** update aws-sdk-go-v2 monorepo ([627e5b8](https://github.com/mogenius/renovate-operator/commit/627e5b8b9a459f35041a64baa03833fb2cfaf143))
* **deps:** update aws-sdk-go-v2 monorepo ([9299e8b](https://github.com/mogenius/renovate-operator/commit/9299e8b46d0ecd73420d00a0acd1ffb0eb780d4f))
* **deps:** update go module directive to v1.27.2 ([30902d8](https://github.com/mogenius/renovate-operator/commit/30902d87b331ebeffef2fd8ccf1105e4df1addc5))
* **deps:** update golang docker tag to v1.27.2 ([fa6c512](https://github.com/mogenius/renovate-operator/commit/fa6c512af66ae763183a424fb8d4f7075f15cb1f))
* **deps:** update module github.com/alicebob/miniredis/v2 to v2.40.0 ([5b7bd78](https://github.com/mogenius/renovate-operator/commit/5b7bd789bf5435400500e399e46cf908511032db))
* **deps:** update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.114.2 ([703c76f](https://github.com/mogenius/renovate-operator/commit/703c76fb8bb81f0b8f3c9866de91e0415d230c99))
* **deps:** update module github.com/prometheus/client_golang to v1.25.0 ([ebdfdf5](https://github.com/mogenius/renovate-operator/commit/ebdfdf514b0d782ecb1efbf223a0f5359a4a59b8))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.25.2 ([636e89c](https://github.com/mogenius/renovate-operator/commit/636e89c3f80cb7a04270f81dfa0efbf7f0b750aa))
* **deps:** update opentelemetry ([2feb3a3](https://github.com/mogenius/renovate-operator/commit/2feb3a31d401dac3dc68315efa14255405fc3158))
* **oidc:** append id_token_hint to RP-initiated logout redirect ([e12f01d](https://github.com/mogenius/renovate-operator/commit/e12f01d55ee70a4efdde2b1728d8c93741b577eb)), closes [#691](https://github.com/mogenius/renovate-operator/issues/691)
* **webhooks:** add missing bitbucket case to WebhookEndpointPath ([6b4850a](https://github.com/mogenius/renovate-operator/commit/6b4850a9f0f9dadc4bc23bc3230e83e82882bad1)), closes [#702](https://github.com/mogenius/renovate-operator/issues/702)

## [6.4.0](https://github.com/mogenius/renovate-operator/compare/6.3.0...6.4.0) (2026-09-28)


### Features

* adding keyboard navigation support for the ui ([1ddbd3a](https://github.com/mogenius/renovate-operator/commit/1ddbd3a79da0a0bf147dfbe4ab0553269818a131))
* **metrics:** adding metrics wether a config-migration is needed for a repository ([a31d6d3](https://github.com/mogenius/renovate-operator/commit/a31d6d393da9d2b5ca43a9a5bbd8b5e6f8359afc)), closes [#667](https://github.com/mogenius/renovate-operator/issues/667)
* new RenovateJobTemplate crds to define shared renovate configs ([542bf3e](https://github.com/mogenius/renovate-operator/commit/542bf3e6e6bae59f68c44a3b0e9fe83ef4495b39)), closes [#420](https://github.com/mogenius/renovate-operator/issues/420)
* **valkey:** support connecting to a Valkey cluster ([12fb695](https://github.com/mogenius/renovate-operator/commit/12fb6955d6d44c57149fec345ac93743b8a4e7b8)), closes [#693](https://github.com/mogenius/renovate-operator/issues/693)


### Bug Fixes

* **deps:** update aws-sdk-go-v2 monorepo ([eb4b36b](https://github.com/mogenius/renovate-operator/commit/eb4b36b060e8d6f0181ee64dd7a6d9cc5eb7f9c2))
* **deps:** update aws-sdk-go-v2 monorepo ([b4f3b5b](https://github.com/mogenius/renovate-operator/commit/b4f3b5beeaf36757f2e1eae8a8ccb19f44ee3cdc))
* **deps:** update aws-sdk-go-v2 monorepo ([3ecf37d](https://github.com/mogenius/renovate-operator/commit/3ecf37dc8e6287483e688f55848ffeb67e756cf0))
* **deps:** update kubernetes monorepo to v0.37.1 ([dd5fcde](https://github.com/mogenius/renovate-operator/commit/dd5fcde2d5bb6a437896989fd625c2cb5dcd3c13))
* **deps:** update module github.com/netresearch/go-cron to v0.16.1 ([6c55d0f](https://github.com/mogenius/renovate-operator/commit/6c55d0ffd63b538dc1d06600fda30d2218d26d99))
* **deps:** update module github.com/valkey-io/valkey-go to v1.0.78 ([548fcd7](https://github.com/mogenius/renovate-operator/commit/548fcd79dcfbfc33fcd5ffeba053726f0552169c))
* **deps:** update module golang.org/x/oauth2 to v0.37.0 ([6b6e0c1](https://github.com/mogenius/renovate-operator/commit/6b6e0c15b87041242e60e3a0428a44b06aa0114e))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.25.1 ([1a46444](https://github.com/mogenius/renovate-operator/commit/1a46444ff245f2fcf9152200929f98eb7394be46))
* **deps:** update node.js to v24.21.0 ([68783fc](https://github.com/mogenius/renovate-operator/commit/68783fc838cd4e3dc829d63224d222d7772373c2))
* **deps:** update react monorepo to v19.3.0 ([7d19a1a](https://github.com/mogenius/renovate-operator/commit/7d19a1ae8e22491e9892d83dc2cc188063988aa3))
* **deps:** update registry.k8s.io/kubectl docker tag to v1.37.1 ([8c00fa0](https://github.com/mogenius/renovate-operator/commit/8c00fa09447aef52f3b52c25641560303f03fb7b))
* **discovery:** propagate Renovate's exit code from the discovery job ([5649b60](https://github.com/mogenius/renovate-operator/commit/5649b609c55965847efc5e372c0658a714b7a07b))
* do not rely on secret list to set the owner reference ([347cb9c](https://github.com/mogenius/renovate-operator/commit/347cb9c6cc0e9f1fc7cbed780ff6b018425bf832))
* redis secret name might get too long, use generate name ([20b66f0](https://github.com/mogenius/renovate-operator/commit/20b66f0ae34850049861792130708f7d1c31c613))
* the redis/ valkey cache secret attaches to job lifecycle ([8ee0f21](https://github.com/mogenius/renovate-operator/commit/8ee0f21ad9eea8dd97dbb19be36e2ceaccee3418))
* **ui:** redirect to login if unauthenticated read is not enabled anywhere ([da53dbd](https://github.com/mogenius/renovate-operator/commit/da53dbdd97ee8510a7d9f089f2859be81680134b)), closes [#601](https://github.com/mogenius/renovate-operator/issues/601)
* **ui:** trigger only the projects the filters left visible ([97f60f0](https://github.com/mogenius/renovate-operator/commit/97f60f009d3c063ef16f03c88faee3abaf58d743)), closes [#626](https://github.com/mogenius/renovate-operator/issues/626)

## [6.3.0](https://github.com/mogenius/renovate-operator/compare/6.2.0...6.3.0) (2026-09-04)


### Features

* **ui:** guided first-run setup with in-flight spinners ([23fb67f](https://github.com/mogenius/renovate-operator/commit/23fb67fd3ff2084126c14c8bcb1d65998e6314e2))


### Bug Fixes

* **deps:** update go module directive to v1.27.1 ([f74a928](https://github.com/mogenius/renovate-operator/commit/f74a92817bbd1039ba345adef74400fb4ba8d029))
* **deps:** update helm release valkey to v0.12.0 ([c26ecea](https://github.com/mogenius/renovate-operator/commit/c26ecea320a27d6659dd8694d82e7c8fb7e00b13))
* **deps:** update module github.com/alicebob/miniredis/v2 to v2.39.0 ([997bf58](https://github.com/mogenius/renovate-operator/commit/997bf580d19bc74e557d055ab8d8c403a5d2e6fc))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.25.0 ([46673fc](https://github.com/mogenius/renovate-operator/commit/46673fc47ea6d0bbc940e3899f31596be0062a4f))
* **ui:** keep filter summary visible while scrolling ([0fd3b6f](https://github.com/mogenius/renovate-operator/commit/0fd3b6f638e5e301c2248242d420d788f76c7363))
* **ui:** remove duplicate info icon left by move operation ([dc0e0f1](https://github.com/mogenius/renovate-operator/commit/dc0e0f1f98fc0909b5a431d34576019dadcb2e3f))

## [6.2.0](https://github.com/mogenius/renovate-operator/compare/6.1.0...6.2.0) (2026-09-02)


### Features

* **ui:** info icon on job cards showing discovery config ([#652](https://github.com/mogenius/renovate-operator/issues/652)) ([9e126b9](https://github.com/mogenius/renovate-operator/commit/9e126b9c9907e905ed30398132bad59b13ac32fb))
* **ui:** show provider logo in RenovateJob card header ([#651](https://github.com/mogenius/renovate-operator/issues/651)) ([5fa1b47](https://github.com/mogenius/renovate-operator/commit/5fa1b472206aab24ab9a384c0870ef98914d1f6c))


### Bug Fixes

* **deps:** update golang docker tag to v1.27.1 ([4359402](https://github.com/mogenius/renovate-operator/commit/43594024f4d9e13f9ac47492e764ff113d815c89))
* **deps:** update module github.com/coreos/go-oidc/v3 to v3.21.0 ([5c10211](https://github.com/mogenius/renovate-operator/commit/5c102113922e6fc632d2dccaa1e9dec77eb2f23a))
* **helm:** adding missing rbac permissions for renovatejob and project finalizers ([a8f2289](https://github.com/mogenius/renovate-operator/commit/a8f2289757713e86a6ca1bf7fc65cd58f3b9ee05)), closes [#645](https://github.com/mogenius/renovate-operator/issues/645)
* **ui:** info icon tooltip clipping and position ([#654](https://github.com/mogenius/renovate-operator/issues/654)) ([7c69cc5](https://github.com/mogenius/renovate-operator/commit/7c69cc55fcd98a91feef5e0979040a4127e11ff2))

## [6.1.0](https://github.com/mogenius/renovate-operator/compare/6.0.1...6.1.0) (2026-09-01)


### ⚠️ Upgrade Notice

Project state has been moved from the `RenovateJob` CRD into a dedicated `RenovateProject` CRD to avoid etcd object size limits. After upgrading, all existing projects will be absent until the next discovery run repopulates them — no data is lost, discovery will restore the state automatically.


### Features

* add annotation based trigger to the renovateproject ([482c6c7](https://github.com/mogenius/renovate-operator/commit/482c6c7a67d59b35f222797284e82fac646ce4d2))
* extract project status into a separate crd per project ([fb2bccf](https://github.com/mogenius/renovate-operator/commit/fb2bccf1f3aa8256bab680a9f19a6e05b9ae1740)), closes [#616](https://github.com/mogenius/renovate-operator/issues/616)


### Bug Fixes

* **chart:** adding permissions for renovateprojects ([bc08342](https://github.com/mogenius/renovate-operator/commit/bc08342b184b88801814dfecf365930aaf0f0152))
* **chart:** install every CRD from the hook, not just renovatejobs ([eebd949](https://github.com/mogenius/renovate-operator/commit/eebd949ab491ffcde4016c44139ae2fbc6b5c289))
* **deps:** update aws-sdk-go-v2 monorepo ([040d7ce](https://github.com/mogenius/renovate-operator/commit/040d7ce78f8df50fabcabb1828a0e354dc33d1d2))
* **deps:** update go to 1.27.0 ([8aeb903](https://github.com/mogenius/renovate-operator/commit/8aeb903a72749ff2683462c54252494eebbdfa82))
* **deps:** update kubernetes monorepo to v0.36.4 ([7763702](https://github.com/mogenius/renovate-operator/commit/7763702bc5f788cf0d031c2ee82ad972772840b8))
* **deps:** update kubernetes monorepo to v0.37.0 ([d1993b2](https://github.com/mogenius/renovate-operator/commit/d1993b2c0252977a169241aaccd7a370c445f0e9))
* **deps:** update module github.com/aws/aws-sdk-go-v2/config to v1.33.2 ([e990156](https://github.com/mogenius/renovate-operator/commit/e990156e900f5cb783d19a83d65f355d30379ef3))
* **deps:** update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.110.0 ([105ee2b](https://github.com/mogenius/renovate-operator/commit/105ee2b9663def2e4cabe069f8d7a06a98f0323d))
* **deps:** update module github.com/netresearch/go-cron to v0.16.0 ([ef0d2e1](https://github.com/mogenius/renovate-operator/commit/ef0d2e135446b1605fa008b7fd01dbd03e5f772d))
* **deps:** update node.js to v24.20.0 ([b4703c5](https://github.com/mogenius/renovate-operator/commit/b4703c56af9968cdded947346992e45352dbca81))
* **deps:** update opentelemetry ([eb1d0f5](https://github.com/mogenius/renovate-operator/commit/eb1d0f5a2ca59634d4a12dd540a92ca9a8fdce44))
* **deps:** update registry.k8s.io/kubectl docker tag to v1.37.0 ([7cda93b](https://github.com/mogenius/renovate-operator/commit/7cda93b60e88b1133bc82aec274de502d1d7ea07))
* do not log partial pem data if pem is not valid ([ccf8985](https://github.com/mogenius/renovate-operator/commit/ccf89850615e0a39f97190f091955dc9db9b5f26))
* forbid usage of github apps if provider.name != github ([7105f19](https://github.com/mogenius/renovate-operator/commit/7105f19469436d3147bc16032f16991601627731))
* golang 1.27 improvements ([019749b](https://github.com/mogenius/renovate-operator/commit/019749bbd587dd0caf0fea4a03f18cd8b4d8897e))
* keep PR activity metrics when a run aborts with repository-changed ([a174da2](https://github.com/mogenius/renovate-operator/commit/a174da244dfc2ba320c9eb90c714f5d5f75ebaec))
* make crd project field immutable ([0b98c6a](https://github.com/mogenius/renovate-operator/commit/0b98c6a6da80b9098b21448ced8947671b8e1aed))
* **otel:** minor tracing improvements ([2536349](https://github.com/mogenius/renovate-operator/commit/25363493a20d35297ac1e1060734a5ae5eedb92e))
* possible sync errors in discovery agent ([53baee4](https://github.com/mogenius/renovate-operator/commit/53baee49ea15841a3818a3969349a41e0fed9d9c))
* return StatusUnauthorized regardless of a matching job ([0ddb1b9](https://github.com/mogenius/renovate-operator/commit/0ddb1b95ca130724771ec5db01d817b4db512a95))
* **ui:** errors if the ui reloads while the tooltip is visible ([dd6a318](https://github.com/mogenius/renovate-operator/commit/dd6a31850a511f0bb35538da44e9f0c7e0a6b41b))
* **ui:** stop the project table overflowing in Chrome ([9b93963](https://github.com/mogenius/renovate-operator/commit/9b9396375d0e754ee08a3a589c29d7322210ab01))

## [6.0.1](https://github.com/mogenius/renovate-operator/compare/6.0.0...6.0.1) (2026-08-20)


### Bug Fixes

* adding list and watch for configmaps ([acca1b9](https://github.com/mogenius/renovate-operator/commit/acca1b9874457965d4f2ace065c8df040a5a960a))
* badges clipped at top on hover ([d1a7365](https://github.com/mogenius/renovate-operator/commit/d1a73657fac527303d3bcf218592d34648484c11)), closes [#606](https://github.com/mogenius/renovate-operator/issues/606)
* **deps:** update aws-sdk-go-v2 monorepo ([35b2e4f](https://github.com/mogenius/renovate-operator/commit/35b2e4f9ad89ba60141fb02ca1ac678c7171a20f))
* **deps:** update golang docker tag to v1.27.0 ([5d33f66](https://github.com/mogenius/renovate-operator/commit/5d33f668f070ce381c989e85081d4cf2c7859547))
* **deps:** update module github.com/valkey-io/valkey-go to v1.0.77 ([b547b87](https://github.com/mogenius/renovate-operator/commit/b547b8701d4c97967f8d7b2fdd0db37d523c810c))
* **deps:** update registry.k8s.io/kubectl docker tag to v1.36.4 ([3fb072f](https://github.com/mogenius/renovate-operator/commit/3fb072ffe56cbf6a8f7edd4b8dd1c60edcb8fd0b))
* **otel:** semconv sdk mismatch ([a002ecf](https://github.com/mogenius/renovate-operator/commit/a002ecf8a7c2d7486fa98a4049796be517e5fa72))
* reduce amount of unnecessary reconciler loops ([5df6b37](https://github.com/mogenius/renovate-operator/commit/5df6b3735361a99717cb02fe432f03b41e0ec59d))
* save the hash of the renovate inline config to reduce api calls ([2f3d7db](https://github.com/mogenius/renovate-operator/commit/2f3d7db972041323975852d5ec1d6e7dc7e23f3e))

## [6.0.0](https://github.com/mogenius/renovate-operator/compare/5.6.0...6.0.0) (2026-08-14)


### ⚠ BREAKING CHANGES

* **auth:** authorization is on by default when authentication is activated. If you're running the operator in an environment where authorization isn't needed but you still want to use authentication, e. G.: in your homelab, you can disable it by setting authorization.enabled = false (or AUTHORIZATION_ENABLED='false' env var) to rely soley on authentication
* **ui:** A RenovateJob with no access configuration is now hidden from everyone once UI authentication is enabled, where before it was visible to every authenticated user. Installs without an auth provider are unaffected. GitHub OAuth installs using groups must set auth.github.orgGroups=true. See the migration guide at docs/migration/migration-v5-to-v6.md for more info.
* The deprecated job identifiers are now removed. The renovate-operator actively migrated them since quite a few versions so you shouldn't be affected but we still marked it as breaking change.
* **security:** RenovateJobs may no longer declare hostPath volumes, privileged containers or allowPrivilegeEscalation. The API server rejects them, and existing objects using them become unapplyable. The rest of the added policy engine is purely optional and disabled by default. Look at the migration guide docs/migration/migration-v5-to-v6.md for further explanations.

### Features

* **auth:** add authorization master switch ([35e7bdd](https://github.com/mogenius/renovate-operator/commit/35e7bdd189cdb00cfae81f8f39cd6c0a07fa133f))
* **github-app:** promote native github integration from beta to stable ([be77ce5](https://github.com/mogenius/renovate-operator/commit/be77ce5e977785f6292ecc4e0e52d0b4796dbac5))
* **operator:** support inline and configmap-based renovate config ([2d3df52](https://github.com/mogenius/renovate-operator/commit/2d3df526437fc1e548d4b787d0f2f964d5bfe4c4))
* replace persistent debug with single push debug ([225d516](https://github.com/mogenius/renovate-operator/commit/225d5161418d80b119fbfc058ef15a86ed3ae5cc)), closes [#561](https://github.com/mogenius/renovate-operator/issues/561)
* **security:** add optional policy engine to harden renovate runs ([1f0caf2](https://github.com/mogenius/renovate-operator/commit/1f0caf2d34a46deb8dfc1faa17cec4d9a25c9421))
* **ui:** add access model for reader, admins, and anonymous access ([09b9e6e](https://github.com/mogenius/renovate-operator/commit/09b9e6eca04e9aba06c529f18cf8359cd23f9fd6)), closes [#380](https://github.com/mogenius/renovate-operator/issues/380)
* **ui:** pin toolbar and search to the top ([#572](https://github.com/mogenius/renovate-operator/issues/572)) ([9e894f1](https://github.com/mogenius/renovate-operator/commit/9e894f15b821b5f511f00525e9701c83463575c0))


### Bug Fixes

* **auth:** match the OIDC group filter case-insensitively ([58d8f92](https://github.com/mogenius/renovate-operator/commit/58d8f92fe803781ecfe1da924d2f56383809e442))
* deacviate all trigger buttons if job hasnt been accepted by policy ([4d40c07](https://github.com/mogenius/renovate-operator/commit/4d40c07f03c07c3d6e34db8c00f35f3d9980c088))
* **deps:** update aws-sdk-go-v2 monorepo ([4966344](https://github.com/mogenius/renovate-operator/commit/4966344c31ceb263d1a52b4ea9904eecb09067b1))
* **deps:** update go module directive to v1.26.6 ([1107806](https://github.com/mogenius/renovate-operator/commit/11078061538797271416377d2331012f31bee8af))
* **deps:** update golang docker tag to v1.26.6 ([f52ac7c](https://github.com/mogenius/renovate-operator/commit/f52ac7c1806e2461c34713b4811bfa041cb40ab2))
* **deps:** update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.107.1 ([ad4c84b](https://github.com/mogenius/renovate-operator/commit/ad4c84b332592245d0e4421dda7e867fa1929c92))
* **deps:** update opentelemetry to v1.45.0 ([f497c81](https://github.com/mogenius/renovate-operator/commit/f497c8110d4096eda01c39a69441d4acb3dbc906))
* **deps:** update opentelemetry-go-contrib monorepo ([68cf1d2](https://github.com/mogenius/renovate-operator/commit/68cf1d24141e9d974639be4b248a636329753522))
* **metrics:** do not count approval pending PRs towards metrics ([863191c](https://github.com/mogenius/renovate-operator/commit/863191ceca06544753a86a76f4bb7f1acea16f6e)), closes [#584](https://github.com/mogenius/renovate-operator/issues/584)
* **parser:** do not add branches where no pr has been created yet ([a319bbe](https://github.com/mogenius/renovate-operator/commit/a319bbe767fc95dd1c4c3b9c36494196ab38d27d)), closes [#584](https://github.com/mogenius/renovate-operator/issues/584)
* **ui:** adapt the height of various objects to be more compact and coherent ([8b25b93](https://github.com/mogenius/renovate-operator/commit/8b25b93b5dc3df2a697cf96087a607c577d445fe)), closes [#559](https://github.com/mogenius/renovate-operator/issues/559)
* **ui:** add autoscroll and skip to top/bottom buttons in logs ([dafc88f](https://github.com/mogenius/renovate-operator/commit/dafc88f5dfbac79b62f0c199d5639120086e115b))


### Code Refactoring

* drop legacy job labels ([619e474](https://github.com/mogenius/renovate-operator/commit/619e474bd9603cc92dbbaa4533e7214486dd0b37))

## [5.6.0](https://github.com/mogenius/renovate-operator/compare/5.5.0...5.6.0) (2026-08-06)


### Features

* **chart:** add optional ListenerSet support to Helm chart ([50a8481](https://github.com/mogenius/renovate-operator/commit/50a84813d145fcbf0996215e2eb70562e64fb173))
* **parser:** enable report type logging by default and add parsing capabilities ([db56188](https://github.com/mogenius/renovate-operator/commit/db56188de993bd01e3a794393427b4b54cf9026a)), closes [#571](https://github.com/mogenius/renovate-operator/issues/571)
* **ui:** remember expansion of job cards([#547](https://github.com/mogenius/renovate-operator/issues/547)) ([2c72d82](https://github.com/mogenius/renovate-operator/commit/2c72d82738e312aa79f435f2f201688fedaba1d1))


### Bug Fixes

* **deps:** update aws-sdk-go-v2 monorepo ([c2ca29e](https://github.com/mogenius/renovate-operator/commit/c2ca29ea7114006c633b122eed43541d2ccc0342))
* **deps:** update aws-sdk-go-v2 monorepo ([a9eeffd](https://github.com/mogenius/renovate-operator/commit/a9eeffd5b2fa17f4f530bf9ec240ae93b191b4d4))
* **deps:** update aws-sdk-go-v2 monorepo ([c1da762](https://github.com/mogenius/renovate-operator/commit/c1da7626ac3e43511ec3400856ec93d02e56dc8c))
* **deps:** update aws-sdk-go-v2 monorepo ([1df1927](https://github.com/mogenius/renovate-operator/commit/1df1927273e2ccbea3f2d31dfeb708cbfcaee6e8))
* **deps:** update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.106.4 ([b7fbe44](https://github.com/mogenius/renovate-operator/commit/b7fbe449e6b24b04eb92c33055591915f5087958))
* **deps:** update module github.com/netresearch/go-cron to v0.15.1 ([10275a9](https://github.com/mogenius/renovate-operator/commit/10275a9cecab4b3b7826a17740f6af9ee71eb3f9))
* **deps:** update node.js to v24.18.1 ([504be2e](https://github.com/mogenius/renovate-operator/commit/504be2e181cbd0fa38782d41a701eeb843c67418))
* **deps:** update node.js to v24.19.0 ([8611259](https://github.com/mogenius/renovate-operator/commit/86112596ab252a00ea34c7f02df5312a54defd08))
* isolate executor jobs from autodiscovery ([cec8f37](https://github.com/mogenius/renovate-operator/commit/cec8f37e09fa1f7261e474e8f09d122cb3ce7775)), closes [#498](https://github.com/mogenius/renovate-operator/issues/498)
* **rbac:** narrow down secrets access ([d426bc8](https://github.com/mogenius/renovate-operator/commit/d426bc824ddf12a90068a413f1a2af01fe116a6f))
* **ui:** add Bitbucket Server pull request links ([ff7f745](https://github.com/mogenius/renovate-operator/commit/ff7f74580576e4c8c426522382cd557cb1909910))
* **ui:** move expand and collapse buttons on the same line as the search bar ([3c18b75](https://github.com/mogenius/renovate-operator/commit/3c18b75f3b962e80bb47fe42e33c77366c6f98f7))

## [5.5.0](https://github.com/mogenius/renovate-operator/compare/5.4.0...5.5.0) (2026-07-28)


### Features

* add priority class attribute support for pods ([1fc932a](https://github.com/mogenius/renovate-operator/commit/1fc932ab6b103808a2930f431a5740a1ee9971b0))
* **helm:** add values schema ([28d8f88](https://github.com/mogenius/renovate-operator/commit/28d8f881234515dc2ae88a851bb4c249394b2a40))
* **operator:** allow a per-job webhook base URL ([907bbcf](https://github.com/mogenius/renovate-operator/commit/907bbcf85be360ba1e4bcb94e0f6b073917b519f))
* **operator:** validate the format of spec.webhook.baseUrl ([4d11cdd](https://github.com/mogenius/renovate-operator/commit/4d11cdd99833608286f5ae3755012eb13fe951f5))
* **ui:** adding client side project search bar ([7602e4c](https://github.com/mogenius/renovate-operator/commit/7602e4c5798f2132ce582a999f399dd9bf967470)), closes [#537](https://github.com/mogenius/renovate-operator/issues/537)


### Bug Fixes

* **deps:** update kubernetes monorepo to v0.36.3 ([46acd8f](https://github.com/mogenius/renovate-operator/commit/46acd8f1f153f8815682fbb9a95d76f867f451ad))
* **deps:** update module github.com/prometheus/client_golang to v1.24.1 ([0386cef](https://github.com/mogenius/renovate-operator/commit/0386cef00e197dcd9fc469fa481bc71b0a788d3d))
* **deps:** update registry.k8s.io/kubectl docker tag to v1.36.3 ([0762855](https://github.com/mogenius/renovate-operator/commit/07628553761c4c96d847815d2442555594581b0b))
* **operator:** match synced webhooks on job identity, not full URL ([adf5bf5](https://github.com/mogenius/renovate-operator/commit/adf5bf598244d9420cd0820d774851c5a8498dd7))
* ran go fix against the codebase ([7b7fea9](https://github.com/mogenius/renovate-operator/commit/7b7fea9646377bd2096e5410c3b85d66faf31e53))
* **s3:** add missing trailing slash to pathname [#542](https://github.com/mogenius/renovate-operator/issues/542) ([fe99fe3](https://github.com/mogenius/renovate-operator/commit/fe99fe3cd8281549244e782c01a680e2ea100a9e))

## [5.4.0](https://github.com/mogenius/renovate-operator/compare/5.3.0...5.4.0) (2026-07-23)


### Features

* adding public endpoint option ([95b600a](https://github.com/mogenius/renovate-operator/commit/95b600adaef539443407c2bf66f2233204087a15)), closes [#502](https://github.com/mogenius/renovate-operator/issues/502)
* **helm:** Allow overriding the webhook baseUrl ([8e69df7](https://github.com/mogenius/renovate-operator/commit/8e69df78acd47998d032ca95a3f2249ef48011c9))
* hydrate metrics from crd state on startup ([6ba5a20](https://github.com/mogenius/renovate-operator/commit/6ba5a204b1566a61e46f25ac54c5b39359165b7c))
* improve grafana dashboard with new metrics ([cc454dd](https://github.com/mogenius/renovate-operator/commit/cc454dde42ded2dd01e0dd7a9fd0254578504e1a))
* **metrics:** expand Prometheus/OTel metrics for SRE and SecOps ([d58b98f](https://github.com/mogenius/renovate-operator/commit/d58b98fe9be0af9f265053957fe9e43274ecff3c))
* unify last Run and scheduled at into lastTransition ([2401ed4](https://github.com/mogenius/renovate-operator/commit/2401ed4793e51c4ce00f06003acaa48513832af5))


### Bug Fixes

* add metric hydration for missing metrics ([0f58f9c](https://github.com/mogenius/renovate-operator/commit/0f58f9cee90ebca6bbf859e270afc25c617da7be))
* adding missing metrics for gitea and bitbucket webhooks ([ecd9d9c](https://github.com/mogenius/renovate-operator/commit/ecd9d9c29ac7952fcb4687eac95f3f1d439d938b))
* **deps:** update aws-sdk-go-v2 monorepo ([7a640e6](https://github.com/mogenius/renovate-operator/commit/7a640e606b0a1fd230f05ff7dcc254f08191a410))
* **deps:** update dependency react to v19.2.8 ([d8db772](https://github.com/mogenius/renovate-operator/commit/d8db772932b7b6aab06b55d61bb4c902cd350653))
* **deps:** update dependency react-dom to v19.2.8 ([6b576ba](https://github.com/mogenius/renovate-operator/commit/6b576ba2d3954f7ab1c7dac5c54327a518527806))
* **deps:** update helm release valkey to v0.11.0 ([1813e0a](https://github.com/mogenius/renovate-operator/commit/1813e0a5685a54bc42d3e35fbf801d4b4960d624))
* **deps:** update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.106.0 ([d8af1d5](https://github.com/mogenius/renovate-operator/commit/d8af1d5c83d5274e3a493ad453d79df8f1307fe5))
* **otel:** upgrade semconv to match otel sdk version ([579a29a](https://github.com/mogenius/renovate-operator/commit/579a29a7ac90a6052ba4ef3b146684c8cd903f32))

## [5.3.0](https://github.com/mogenius/renovate-operator/compare/5.2.0...5.3.0) (2026-07-21)


### Features

* add extra labels to renovate job pods from global label templates ([8506a24](https://github.com/mogenius/renovate-operator/commit/8506a240b746d2b9d87962c431f30be4abc0cb78)), closes [#457](https://github.com/mogenius/renovate-operator/issues/457)
* adding a button to download the selected logs in the ui ([6552d39](https://github.com/mogenius/renovate-operator/commit/6552d3977bfbb4a4c50f2c6bbc7d562f0e782f82)), closes [#508](https://github.com/mogenius/renovate-operator/issues/508)
* adding the option for the cron parser to support jenkins style hash parsers ([3685505](https://github.com/mogenius/renovate-operator/commit/3685505fa190b387680769d48de87120a2302a0f)), closes [#495](https://github.com/mogenius/renovate-operator/issues/495)
* **ui:** persist log level filter ([e63e8ab](https://github.com/mogenius/renovate-operator/commit/e63e8ab7f99c3337a72588ada96b6508efc2853f))


### Bug Fixes

* adding printer columns to renovatejob crd ([0cc97c1](https://github.com/mogenius/renovate-operator/commit/0cc97c1deae6ca9e650860f63b6d81d261920c30))
* **deps:** update aws-sdk-go-v2 monorepo ([4be0aaf](https://github.com/mogenius/renovate-operator/commit/4be0aafc1ff63135e39115cc18da63f3a1a0ef9c))
* **deps:** update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.105.2 ([998ff8c](https://github.com/mogenius/renovate-operator/commit/998ff8ce59b8f8ff4b55acae89442377c1d4b26d))
* **deps:** update module github.com/go-logr/logr to v1.4.4 ([a50454e](https://github.com/mogenius/renovate-operator/commit/a50454e8b09aebf9bd1bfb7c0b52c29ea66ad2b8))
* **deps:** update module github.com/prometheus/client_golang to v1.24.0 ([5f79fb2](https://github.com/mogenius/renovate-operator/commit/5f79fb2692e8d4fa12e0b8035a5623002ae4397c))
* honor group settings when authorizing users ([da04964](https://github.com/mogenius/renovate-operator/commit/da04964c9030d6e3ad10801756903aada3cb6103))

## [5.2.0](https://github.com/mogenius/renovate-operator/compare/5.1.0...5.2.0) (2026-07-10)


### Features

* **helm:** add externalKeyValueStore values for external connections ([09e2cc3](https://github.com/mogenius/renovate-operator/commit/09e2cc31ccb636568a08ebe8990a1bb7b8a7c6c4))
* **operator:** support username and TLS for host-based Valkey config ([869635a](https://github.com/mogenius/renovate-operator/commit/869635a3a06e267e04de0fa74ab0e9630b02a22e))


### Bug Fixes

* correctly escape spaces in user password when building the valkey url ([93c47c7](https://github.com/mogenius/renovate-operator/commit/93c47c768e218b44ccd96b8fe9f7bf857ba248df))
* **helm:** grafana dashboard label selector allow default overwrite ([1655691](https://github.com/mogenius/renovate-operator/commit/16556913fdc1ed7ebd01a30b17fc465bd11bb1ad)), closes [#485](https://github.com/mogenius/renovate-operator/issues/485)
* **operator:** surface the underlying error when KV store init fails ([9f91cf0](https://github.com/mogenius/renovate-operator/commit/9f91cf058a821702e1b0f6efafe214141ea85254))
* **ui:** do not close log expansion if logs are selected ([21da12f](https://github.com/mogenius/renovate-operator/commit/21da12f7329e61d22cd9329a27803f5ff78a0925)), closes [#491](https://github.com/mogenius/renovate-operator/issues/491)
* **webhook:** Trigger Renovate on BitBucket PR merge ([d88d8b0](https://github.com/mogenius/renovate-operator/commit/d88d8b0cf2864b55369131ef78c88572ea31d4fe))
* **webhook:** Trigger Renovate on Forgejo PR merge ([71c1097](https://github.com/mogenius/renovate-operator/commit/71c1097259afc75cac27359fa3b388e2888532c3))
* **webhook:** Trigger Renovate on Gitea PR merge ([4935563](https://github.com/mogenius/renovate-operator/commit/4935563f6ccfd22f65faa58890d6fd31c1aecc61))
* **webhook:** Trigger Renovate on Github PR merge ([02a522c](https://github.com/mogenius/renovate-operator/commit/02a522c5701e9ae0a0214f17362799ecf4cc3414))
* **webhook:** Trigger Renovate on Gitlab MR merge ([e8000cb](https://github.com/mogenius/renovate-operator/commit/e8000cb65825084426f4261423b515d93d4d825d)), closes [#463](https://github.com/mogenius/renovate-operator/issues/463)

## [5.1.0](https://github.com/mogenius/renovate-operator/compare/5.0.1...5.1.0) (2026-07-09)


### Features

* **ui:** make the OIDC groups claim name configurable ([9359d11](https://github.com/mogenius/renovate-operator/commit/9359d110f868f5f73dee50ef65fcf0c42f012533))


### Bug Fixes

* **deps:** update aws-sdk-go-v2 monorepo ([98eed90](https://github.com/mogenius/renovate-operator/commit/98eed90a6d96646e9d926c1a1c9e8f7696e8f391))
* **deps:** update module github.com/coreos/go-oidc/v3 to v3.20.0 ([52e8119](https://github.com/mogenius/renovate-operator/commit/52e81198b99fdd874a7396ddf863e3b69874f825))
* **ui:** avoid polling missing discovery jobs ([657dbd2](https://github.com/mogenius/renovate-operator/commit/657dbd206df0853b39357ae9aadd75b856f5fba7))

## [5.0.1](https://github.com/mogenius/renovate-operator/compare/5.0.0...5.0.1) (2026-07-08)


### Bug Fixes

* automatic webhook sync for forgejo/gitea does not properly set authorization header if configured ([94acbfb](https://github.com/mogenius/renovate-operator/commit/94acbfbce17328147cbbdc9d443d92e65e14143d)), closes [#476](https://github.com/mogenius/renovate-operator/issues/476)

## [5.0.0](https://github.com/mogenius/renovate-operator/compare/4.14.1...5.0.0) (2026-07-08)


### ⚠ BREAKING CHANGES

* During the development of this feature the existing forgejo webhook sync expirienced a major rewrite. Forgejo users please note the updated docs and plan accordingly

### Features

* add automatic webhook sync for all suported git providers ([90532a5](https://github.com/mogenius/renovate-operator/commit/90532a52d486129fd8a09999762c5c38dc96c1fe))
* add scheme override for auth redirect and webhook base URL ([#452](https://github.com/mogenius/renovate-operator/issues/452)) ([c5128f1](https://github.com/mogenius/renovate-operator/commit/c5128f1a48ad7fe4c70226ab34e9be83e7ab1673))
* adding s3 configuration for renovate job logs and caching ([1010817](https://github.com/mogenius/renovate-operator/commit/1010817197fd15aa793fd1249d985937635bf7a9)), closes [#329](https://github.com/mogenius/renovate-operator/issues/329)
* allow setting the webhook host to the ui host for small deployments ([738cd2f](https://github.com/mogenius/renovate-operator/commit/738cd2f6e5954904e417c56966a9b0eb7737fd79)), closes [#460](https://github.com/mogenius/renovate-operator/issues/460)
* **operator:** serve UI, API and auth under a configurable sub-path ([58787c2](https://github.com/mogenius/renovate-operator/commit/58787c264d6629c127be65742881396ef36a1a75))
* **webhook:** support Standard Webhooks signature authentication ([#454](https://github.com/mogenius/renovate-operator/issues/454)) ([dd01c86](https://github.com/mogenius/renovate-operator/commit/dd01c865ae1bb039358d1c81313a54e51fe20b0b))


### Bug Fixes

* **deps:** update go module directive to v1.26.5 ([12bebd7](https://github.com/mogenius/renovate-operator/commit/12bebd7edecad8cba3a8286fd9cde3ee55f37a44))
* **deps:** update golang docker tag to v1.26.5 ([afc9d80](https://github.com/mogenius/renovate-operator/commit/afc9d802f0e1ac70f41a7231e24db318e5326778))

## [4.14.1](https://github.com/mogenius/renovate-operator/compare/4.14.0...4.14.1) (2026-07-02)


### Bug Fixes

* **helm:** trim service account name helper ([4f1c0a4](https://github.com/mogenius/renovate-operator/commit/4f1c0a4d2b44a8696708a09b307fc273e4d9c02b))
* **operator:** propagate operator labels to pod templates so pods carry them for NetworkPolicies ([89bff26](https://github.com/mogenius/renovate-operator/commit/89bff26a2185f4b60e873a55b5287980f90379bf))
* **ui:** serve /components/ assets without auth to prevent blank page ([699d755](https://github.com/mogenius/renovate-operator/commit/699d755f0bc5ed98ee516680a0ceb2e78bac362d))

## [4.14.0](https://github.com/mogenius/renovate-operator/compare/4.13.0...4.14.0) (2026-06-25)


### Features

* **helm:** allows adding labels to service monitor ([b3596f1](https://github.com/mogenius/renovate-operator/commit/b3596f140e4a181d9fee087ed1ea81749eeea308))


### Bug Fixes

* **deps:** update node.js to v24.18.0 ([f5ec451](https://github.com/mogenius/renovate-operator/commit/f5ec451402f2d1a7ac5d9d3d82ee0d946dad45f9))
* **forgejo:** address review — drain 404 body, assert DELETE in test ([5684c03](https://github.com/mogenius/renovate-operator/commit/5684c038a52010c9f6a0f4c5e23ccd0d8428c8f6))
* **forgejo:** treat 404 as success when deleting a webhook ([730b30f](https://github.com/mogenius/renovate-operator/commit/730b30f755231af0afc6dbab5bdbf1d21d46ca72))
* **webhook-sync:** address review — real 403 skip, preallocation, log wording ([95705e3](https://github.com/mogenius/renovate-operator/commit/95705e3c96c6b5d73000910ef2e7397279c74da8))
* **webhook-sync:** sync webhooks for autodiscovered repos without a topic ([0a52abf](https://github.com/mogenius/renovate-operator/commit/0a52abfed694a64de88fca6b978d4921585ab98b))

## [4.13.0](https://github.com/mogenius/renovate-operator/compare/4.12.4...4.13.0) (2026-06-22)


### Features

* adding annotation based trigger for job and discovery triggers ([d3b01a3](https://github.com/mogenius/renovate-operator/commit/d3b01a38a54ebea75c139e2f152aae475419bb84)), closes [#413](https://github.com/mogenius/renovate-operator/issues/413)
* **build:** enable image signing ([4901ca0](https://github.com/mogenius/renovate-operator/commit/4901ca065aa778352fef33365510666aa76f239c))
* stream logs of running jobs ([fae694b](https://github.com/mogenius/renovate-operator/commit/fae694be8bbc0fce3a079b5a656f5dbd42d2f19a)), closes [#427](https://github.com/mogenius/renovate-operator/issues/427)
* try best effort matching for webhooks without job or namespace ([29c31f1](https://github.com/mogenius/renovate-operator/commit/29c31f1c0d0bb5f5128ad94276a0008df8f73bad))


### Bug Fixes

* **deps:** update helm release valkey to v0.10.0 ([dfac012](https://github.com/mogenius/renovate-operator/commit/dfac01289e026b642c0d6af2e78b0f43554dc63c))
* **deps:** update module github.com/coreos/go-oidc/v3 to v3.19.0 ([fd031e7](https://github.com/mogenius/renovate-operator/commit/fd031e7c1a9ad8de94dd294b20377b531faf5365))
* **deps:** update module github.com/valkey-io/valkey-go to v1.0.76 ([d47aeac](https://github.com/mogenius/renovate-operator/commit/d47aeaca879f9ea6383a1c7359872126be15e2cb))
* **deps:** update node.js to v24 ([a20b5ca](https://github.com/mogenius/renovate-operator/commit/a20b5cac9aaa7e026fe944bc30a12ee11dccecad))
* **deps:** update node.js to v24.17.0 ([9374b3b](https://github.com/mogenius/renovate-operator/commit/9374b3be885cbab6758b91c583cffacf8a20b912))
* **deps:** update react monorepo to v19 ([d0596d9](https://github.com/mogenius/renovate-operator/commit/d0596d97d3ab946570335fa38606e41c8f36a558))
* **jobs:** trim project label selector if it is too long ([d824e76](https://github.com/mogenius/renovate-operator/commit/d824e76a122861e72918df9c7426cd32a8f1e790)), closes [#436](https://github.com/mogenius/renovate-operator/issues/436)
* **rbac:** allow operator in namespace only mode to patch jobs ([9ef0c22](https://github.com/mogenius/renovate-operator/commit/9ef0c22ea690c91a9fe0b18a179871955ae0f647)), closes [#429](https://github.com/mogenius/renovate-operator/issues/429)
* remove redundant api call on renovate status updates ([432f84f](https://github.com/mogenius/renovate-operator/commit/432f84ffe9515cc1a6bce67ade86afefa775ccc3))
* **ui:** add badge to show if logs are streaming or complete ([47dad6b](https://github.com/mogenius/renovate-operator/commit/47dad6b8d4826898254c5a833f0c9d0bb534e7c9))
* **ui:** react 19 migration ([e4a2f53](https://github.com/mogenius/renovate-operator/commit/e4a2f535e886a70efee074e9c0545163f9d177ca))
* **ui:** set Cache-Control headers on static assets ([#433](https://github.com/mogenius/renovate-operator/issues/433)) ([47772d3](https://github.com/mogenius/renovate-operator/commit/47772d3b906f957d40d6f1b2234bce30622a3ea2))

## [4.12.4](https://github.com/mogenius/renovate-operator/compare/4.12.3...4.12.4) (2026-06-17)


### Bug Fixes

* **ui:** pin all js dependencies to a fixxed version and add renovate manager ([ddf4188](https://github.com/mogenius/renovate-operator/commit/ddf41880d61ac854859033ebc0fe85d25013cda1))

## [4.12.3](https://github.com/mogenius/renovate-operator/compare/4.12.2...4.12.3) (2026-06-17)


### Bug Fixes

* **ui:** downgrade to babel version 7 ([3bd78b7](https://github.com/mogenius/renovate-operator/commit/3bd78b7207ea5c6f2e2a4daba4d70c035f6258ec)), closes [#408](https://github.com/mogenius/renovate-operator/issues/408)

## [4.12.2](https://github.com/mogenius/renovate-operator/compare/4.12.1...4.12.2) (2026-06-17)


### Bug Fixes

* **helm:** add missing patch permission for jobs resources ([f26c522](https://github.com/mogenius/renovate-operator/commit/f26c52243ac083081ec5145a37859b719229532e))

## [4.12.1](https://github.com/mogenius/renovate-operator/compare/4.12.0...4.12.1) (2026-06-16)


### Bug Fixes

* **helm:** allow disabeling pkce using helm values ([b2d07ec](https://github.com/mogenius/renovate-operator/commit/b2d07ec3975b9b6504229112c8a3d8df7135fef9))

## [4.12.0](https://github.com/mogenius/renovate-operator/compare/4.11.0...4.12.0) (2026-06-16)


### Features

* enable pkce auth flow ([efdbe60](https://github.com/mogenius/renovate-operator/commit/efdbe60090c281c5fa7a3e416945d9650013431c)), closes [#186](https://github.com/mogenius/renovate-operator/issues/186)
* **ui:** reflect selected dashboard filter in URL ([fc279a4](https://github.com/mogenius/renovate-operator/commit/fc279a4dfb7c3125d2af547ed80f2306f73a3276))


### Bug Fixes

* **deps:** update go module directive to v1.26.4 ([f3b3e35](https://github.com/mogenius/renovate-operator/commit/f3b3e358a786434b197747fdd380e5c5f04bd5f3))
* **deps:** update kubernetes monorepo to v0.36.2 ([56873a1](https://github.com/mogenius/renovate-operator/commit/56873a1b9c86cd153adadbe0b967400a8404adaf))
* **deps:** update registry.k8s.io/kubectl docker tag to v1.36.2 ([b6a47e0](https://github.com/mogenius/renovate-operator/commit/b6a47e0f35a5e86745b7f2ca484dbf1657c6c231))
* **discovery:** check for discovery job status within the lock to mitigate duplicated discovery-jobs ([3384743](https://github.com/mogenius/renovate-operator/commit/3384743b76be1de35115273d8afdb8d125f81a33))
* **executor:** adding early exit if parallelization limit is already reached ([3d8f191](https://github.com/mogenius/renovate-operator/commit/3d8f1916011630c9501c2cd5eb0ea53700d285e4))
* **executor:** improve loop performance in identifying next project to run ([f80d66f](https://github.com/mogenius/renovate-operator/commit/f80d66fde117ca0ef5b756213cd8c97f49a46c7b))
* **executor:** reduce duplicated api calls by only running ensure redis once per namespace ([dfd8f33](https://github.com/mogenius/renovate-operator/commit/dfd8f332fad3ad2cf807738c3bea3f9667ea65e1))
* return sensible error message if a non existing project is being updated ([253d258](https://github.com/mogenius/renovate-operator/commit/253d258eded97ab589f938f153080baebebe43ce)), closes [#383](https://github.com/mogenius/renovate-operator/issues/383)
* **ui:** place log level badges next to each other ([b32430a](https://github.com/mogenius/renovate-operator/commit/b32430a1d8b1f4cd24457366df34e798acce178d))

## [4.11.0](https://github.com/mogenius/renovate-operator/compare/4.10.1...4.11.0) (2026-06-12)


### Features

* **api:** add runtimeClassName to RenovateJobSpec ([8778caa](https://github.com/mogenius/renovate-operator/commit/8778caa979c3bd97b222a54dcb7baded6dc84f41))
* improve label selector on jobs ([6421374](https://github.com/mogenius/renovate-operator/commit/642137449ead20a31815f2fee4e73dd45ab2431a))
* moving discovery jobs to reconciler based processing ([41649a9](https://github.com/mogenius/renovate-operator/commit/41649a9e50ef9d9c24d8f17a47a7b456e3626a74))
* reconcile project jobs via manager instead of loop ([aa118be](https://github.com/mogenius/renovate-operator/commit/aa118be079841e1da22e3c07a80e8d6b55039bb4))
* skip pending-deletion repos during discovery ([a956471](https://github.com/mogenius/renovate-operator/commit/a9564715092825714900e39452705be79c5a18f2))


### Bug Fixes

* add tracing to job reconciler ([514352a](https://github.com/mogenius/renovate-operator/commit/514352ab68892dde6c2b38759f6bcee13bbc6122))
* adding renovatejob reconciler to check for orphaned jobs ([88ec818](https://github.com/mogenius/renovate-operator/commit/88ec818db6b3aa15aa35a1805d3e227a4b925a8f))
* annotate processed jobs to prevent double processing ([a4e10df](https://github.com/mogenius/renovate-operator/commit/a4e10dfea895c539dc57a5bbc63c561781cfd09c))
* clean up mobile view and only display issues or activity if they exist ([930cd42](https://github.com/mogenius/renovate-operator/commit/930cd42f3f677474994bb85404a812300e10817c))
* do not display loading animation on background reload ([47e1fdf](https://github.com/mogenius/renovate-operator/commit/47e1fdff8e4b4ae94b09d9ec9aaca96f47c00c05))

## [4.10.1](https://github.com/mogenius/renovate-operator/compare/4.10.0...4.10.1) (2026-06-03)


### Bug Fixes

* apply fixxes proposed by go fix command ([d6f5e13](https://github.com/mogenius/renovate-operator/commit/d6f5e137bcee8c28c4900a3d22d99673b06f835c))
* delete successful discovery jobs when DELETE_SUCCESSFUL_JOBS=true ([#377](https://github.com/mogenius/renovate-operator/issues/377)) ([1237620](https://github.com/mogenius/renovate-operator/commit/12376203883c24c938b026ee4b45f0d660bb6628))
* **deps:** update golang docker tag to v1.26.4 ([84e7b85](https://github.com/mogenius/renovate-operator/commit/84e7b859024c9bd8721e35ddc8e0677d7f20c447))
* **deps:** update module github.com/golang-jwt/jwt/v5 to v5.3.1 ([9ec93cd](https://github.com/mogenius/renovate-operator/commit/9ec93cdac2c0530afcbedc4bc18d897f0c1fd0dd))
* **deps:** update module github.com/netresearch/go-cron to v0.15.0 ([785db64](https://github.com/mogenius/renovate-operator/commit/785db64658afe91adeeeb630dcad82f81215e0bd))
* replace depracated controller-runtime scheme with apimachinery ([fdef1a3](https://github.com/mogenius/renovate-operator/commit/fdef1a312606663aacc81bba34df9b63ce51f028))

## [4.10.0](https://github.com/mogenius/renovate-operator/compare/4.9.0...4.10.0) (2026-05-29)


### Features

* adding native github app support ([19221c1](https://github.com/mogenius/renovate-operator/commit/19221c1da01f78d4bd44cea17a7b877d41b9a38d))


### Bug Fixes

* **deployment:** valkey: wrong path of usersExistingSecret ([0545fbd](https://github.com/mogenius/renovate-operator/commit/0545fbd4306c8f926ef47cdf72f5c9157584f538))
* honor valkey db if complete valkey url has been set ([332acef](https://github.com/mogenius/renovate-operator/commit/332acef28ca05d99db95137495e074a5ba3c2577)), closes [#364](https://github.com/mogenius/renovate-operator/issues/364)

## [4.9.0](https://github.com/mogenius/renovate-operator/compare/4.8.1...4.9.0) (2026-05-28)


### Features

* **actions:** migrate from semantic release to release-please ([c0ca31a](https://github.com/mogenius/renovate-operator/commit/c0ca31a4a187444facfc2a250d4f49d564f422ac))


### Bug Fixes

* **deployment:** support custom valkey auth secret ([7e983f1](https://github.com/mogenius/renovate-operator/commit/7e983f1247f5476f3825c4d34d6f64b11e7b7551))
* **deps:** update go module directive to v1.26.3 ([ee5accf](https://github.com/mogenius/renovate-operator/commit/ee5accf1cba518cc9a9c9934720711dc807f3db5))
* **deps:** update kubernetes monorepo to v0.36.1 ([245f409](https://github.com/mogenius/renovate-operator/commit/245f4095fbb16223a2480b770174bdae7b0e4276))
* **deps:** update opentelemetry-go monorepo ([9410306](https://github.com/mogenius/renovate-operator/commit/94103066bee9c79e1a3a7dc3c8bcb51672de1619))
* **deps:** update opentelemetry-go-contrib monorepo ([65a9de8](https://github.com/mogenius/renovate-operator/commit/65a9de8400af5da718a09cf438256791c76f609d))
* do not include v in release-please tag ([d1aa683](https://github.com/mogenius/renovate-operator/commit/d1aa683b3750385bf5a90c62788bbdceba50c106))
* **dockerfile:** use all three version parts for the builder image ([fe0920b](https://github.com/mogenius/renovate-operator/commit/fe0920b9a8cfd5638a0a7d6585ce40c3dc9186f3))
