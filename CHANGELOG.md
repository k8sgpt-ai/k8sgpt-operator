# Changelog

## [0.2.30](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.29...v0.2.30) (2027-01-01)


### Features

* add controllerManager.kubeRbacProxy.enabled flag to disable proxy sidecar ([#849](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/849)) ([2c769b4](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2c769b48b9a4218765859a3b6acf22e4de928f67))
* add tolerations support ([#855](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/855)) ([50d6683](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/50d6683fe41b6c59e58aad4c91104e29ac255cf5)), refs [#767](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/767)
* allow custom annotations on the K8sGPT ServiceAccount ([#887](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/887)) ([81a3e04](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/81a3e0421595ed4976430fa19c46b51ad158f4b1))


### Bug Fixes

* **deps:** update k8s.io/utils digest to 0fdc4ec ([#883](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/883)) ([aae64f1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/aae64f1b54bb4cda159bd16ad3ef274d91f4444e))
* **deps:** update k8s.io/utils digest to 229abab ([#880](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/880)) ([1ab2e98](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1ab2e988c311dbbf8718199b6e2ee546be11e42f))
* **deps:** update k8s.io/utils digest to ca04ba5 ([#858](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/858)) ([4ac631c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4ac631c72d12342e0a2bd1f364fdf8d52605ae46))
* **deps:** update k8s.io/utils digest to cf1189d ([#828](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/828)) ([00ff9c7](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/00ff9c75a8a5c78e4b9b8c311351b850ed60ad6f))
* **deps:** update module google.golang.org/grpc to v1.83.1 [security] ([#843](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/843)) ([4338ffb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4338ffbb1fd8f1b1fe2cac00fe667baf77353381))
* do not panic on extraOptions without backstage ([#878](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/878)) ([00d940f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/00d940f0a060021c6ccd9e143665a7990ff24f64))
* generate one Result per analyzer filter kind ([#868](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/868)) ([7cb2d94](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7cb2d941bb33d364572a0f2a145178862007809f))
* give the Results of the Security and Storage analyzers a valid name ([#899](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/899)) ([7e6c466](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7e6c4660c2ba958db78cb3f6ecdf27963f545c0a))
* keep other K8sGPTs' series in k8sgpt_number_of_results_by_type ([#894](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/894)) ([7eeef50](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7eeef50933c5f2050cc9eb3ba157e8d494e0349a))
* keep remediation diagram labels within cards ([b6d52ee](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b6d52eef0bc2e5a4406d277462f1896d3845d842))
* keep the back-off when the text of an analysis error changes ([#902](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/902)) ([31e1ce8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/31e1ce89e8d79961c1fbd8cb70e949ce13d89c5f))
* keep the latest image tag when spec.version is not set ([#890](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/890)) ([4c3b149](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4c3b1491a8099ca100c452454270005483ac1e08))
* keep the ServiceAccount while another K8sGPT uses it ([#895](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/895)) ([77ce428](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/77ce428d728baac13d007851a385b6671a8b6b1e))
* pass spec.imagePullSecrets to the K8sGPT deployment ([#892](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/892)) ([ceac32c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ceac32c23ee86890aca106fff1c1d0e3105061b7))
* reuse the K8sGPT gRPC client instead of dialling one per reconcile ([#854](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/854)) ([4d324ee](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4d324ee0bf72e661609ad189c64e0014974ffd85))
* roll deployment on AI secret rotation ([#853](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/853)) ([52cda12](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/52cda125d00339863a798c76d369cf05ed992a2e))
* stop docker-buildx duplicating --platform in Dockerfile.cross ([#745](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/745)) ([cf4cb5f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/cf4cb5f2ae87f2bf981221981de6098c81e85778))
* stop reconcile hang on installs with restricted Secrets RBAC ([#877](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/877)) ([5aafeef](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5aafeef77f0189f594a755649a9ba29107a588f7))
* stop reporting stale namespace counts in k8sgpt_number_of_results ([#867](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/867)) ([cd0d240](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/cd0d2405873e15d45c69a3dbe4a3500e425ea6a7))
* stop resending unchanged results to a sink configured with a Secret ([#891](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/891)) ([25cd256](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/25cd2563b765c70aba12ddf267cf0454b25b0d82))
* treat any 2xx response as success in the CloudEvents sink ([#881](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/881)) ([aaacf68](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/aaacf68d6d435ce738b75433d8bd3c10309613c9))


### Other

* **deps:** bump github.com/moby/spdystream from 0.5.0 to 0.5.1 ([#810](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/810)) ([e2fbcba](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e2fbcba0e02bfbcba9a72a3154a4df3c9b5bf290))
* **deps:** bump google.golang.org/grpc from 1.83.1 to 1.83.2 ([#847](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/847)) ([8a8a5f5](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8a8a5f5b97594f9bfb05a4fd26d9f0263cbf301a))
* **deps:** update actions/checkout action to v7 ([#825](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/825)) ([e32f0eb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e32f0ebbc4c525cd6f295f99d4fc7d279636c505))
* **deps:** update actions/setup-go action to v7 ([#830](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/830)) ([ddbc292](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ddbc2929c14f6fcca99008a64ffa7d92b1e9d24e))
* **deps:** update actions/setup-go digest to d8cbb80 ([#875](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/875)) ([bd2d7ca](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/bd2d7cab4044299d6494806083c3e542f7df2b00))
* **deps:** update actions/setup-python action to v7 ([#833](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/833)) ([97b3def](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/97b3def6937779e566a86effa7b1f4c55bbc8699))
* **deps:** update actions/setup-python digest to 6d4fd22 ([#857](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/857)) ([058353f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/058353fdfd81291b3f4edeb28e971c080c21587a))
* **deps:** update actions/setup-python digest to 6d4fd22 ([#870](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/870)) ([caa5f3a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/caa5f3a682e96505936eb79fc2222be8e15832a3))
* **deps:** update actions/upload-artifact action to v7 ([#800](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/800)) ([952201c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/952201cbe0c4c6664e9dbd976d26e0469e003835))
* **deps:** update actions/upload-artifact digest to cf430e0 ([#856](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/856)) ([7ef686a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7ef686a87205a6d9da3b2d513217678681e172dd))
* **deps:** update azure/setup-helm action to v5 ([#834](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/834)) ([931f8ea](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/931f8eaac5034a9ceae58c031e3f48a8674716e2))
* **deps:** update azure/setup-helm digest to 2f5e7bc ([#873](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/873)) ([4c0c30a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4c0c30a601dd42aa0e192f1a7f5745bf90b5c5c7))
* **deps:** update dependency helm to v4 ([#835](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/835)) ([d27dd21](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d27dd21b1dc4d566b18c120f879e2afa2f0e41a4))
* **deps:** update dependency ubuntu to v26 ([#852](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/852)) ([244a4a0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/244a4a0df8188eda3f269700e15bd2ef32a61742))
* **deps:** update docker/build-push-action action to v7 ([#837](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/837)) ([8f61533](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8f615336f8aac7ddbf9e02fcc0b15a55c95b5c9d))
* **deps:** update docker/build-push-action digest to c3c9e26 ([#850](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/850)) ([8714798](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8714798e26411f0d7a6b55b67716ade2dbde930a))
* **deps:** update docker/login-action action to v4 ([#838](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/838)) ([48b3212](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/48b321224be677fcb4127c73f64d76376f36ed3e))
* **deps:** update docker/login-action digest to 81c6f93 ([#859](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/859)) ([542b676](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/542b676faceabc1167e1bf5ea1fc4bc451137dd8))
* **deps:** update docker/login-action digest to 8aa5831 ([#871](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/871)) ([c379e29](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c379e297760308d00ed2669e6402fb65789c9a93))
* **deps:** update docker/login-action digest to c94ce9f ([#756](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/756)) ([3aa6e62](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3aa6e628df565af0e67890a9272b6965a031cac0))
* **deps:** update docker/setup-buildx-action action to v4 ([#839](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/839)) ([1e06622](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1e066225a7da0d9eaf9601bf172cab755377dc2a))
* **deps:** update docker/setup-buildx-action digest to f87e599 ([#851](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/851)) ([ead1c37](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ead1c377541bd4c753cd3c6ad04d51d969896aee))
* **deps:** update googleapis/release-please-action action to v5 ([#840](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/840)) ([46ecdab](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/46ecdab2b9b2f497e30bcd4a6e860a8c142a8c19))
* **deps:** update googleapis/release-please-action digest to 21a2b05 ([#882](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/882)) ([8404528](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8404528c33fe682ec98626bc6c7d218b2519ced9))
* **deps:** update googleapis/release-please-action digest to 27f1e90 ([#888](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/888)) ([55a0dc5](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/55a0dc52e56d81fe296d0e983f0437c40b973bd6))
* **deps:** update googleapis/release-please-action digest to 551209b ([#886](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/886)) ([bad7c71](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/bad7c7177effd7c4ef75ffca497b021f1d9b6574))
* **deps:** update googleapis/release-please-action digest to 668c1de ([#884](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/884)) ([26348ff](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/26348ff45bff0139c569e3c5bcaaac92faa33808))
* **deps:** update softprops/action-gh-release action to v3 ([#841](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/841)) ([44dc081](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/44dc081abf89aab69a533726e701f1dc39512894))
* **deps:** update softprops/action-gh-release digest to 4b16ca3 ([#893](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/893)) ([5f2fbdf](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5f2fbdfdb1ea36fd1240e51ed3bd609fa9cc1870))
* **deps:** update softprops/action-gh-release digest to 76df9a0 ([#885](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/885)) ([af9fa1b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/af9fa1b5ac16be2e1a6ef1a91e85390da185fb5c))
* **deps:** update softprops/action-gh-release digest to 88b7839 ([#879](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/879)) ([2370bb9](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2370bb9996ea6838acd37886eba90f113d54f748))
* **deps:** update softprops/action-gh-release digest to 8a0cd65 ([#872](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/872)) ([dda8abf](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/dda8abf5d8c6a13788ba1fdf68a37cf3f97bd699))
* **deps:** update softprops/action-gh-release digest to a06a81a ([#764](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/764)) ([bb25105](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/bb25105b6923b0e51a147df9d7aecf46d596ac48))
* **deps:** update softprops/action-gh-release digest to b8fc24e ([#889](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/889)) ([e4eb297](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e4eb297ec936610e13790f0d7068dafffa4a12b9))


### Docs

* add auto remediation explainer ([09f4da1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/09f4da1b62421db05a2db599fd5b54dda242032c))
* add SECURITY.md pointing at the k8sgpt policy ([#874](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/874)) ([c799a69](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c799a69e598e057b19b721a42e40063722c68718))
* make DCO the single contributor sign-off ([#864](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/864)) ([48ba240](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/48ba240249f8e50beca0bcf7adb199160a293b20))
* make remediation launch provider agnostic ([abe9a17](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/abe9a17f30fbd3f9cbdb729433490e662b75b412))

## [0.2.29](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.28...v0.2.29) (2026-08-13)


### Features

* add policy-gated auto remediation ([e6a378d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e6a378d63fabfcaaa5d79c2efc72ca92a0fd4ccd))


### Other

* **deps:** update azure/setup-helm digest to 1a275c3 ([#743](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/743)) ([aea60c5](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/aea60c5fe03303da065934717ee33648861234e6))

## [0.2.28](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.27...v0.2.28) (2026-08-13)


### Features

* add Azure API type and custom headers in k8sgpt-operator ([#811](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/811)) ([92cc206](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/92cc2065bbcf23595b2b66c5b57d219a2ccb7bc9))


### Bug Fixes

* **deps:** update module google.golang.org/grpc to v1.79.3 [security] ([#806](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/806)) ([56c5653](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/56c56531556b6c1b02d58a855fb0dd764ccde50a))
* **deps:** update module google.golang.org/grpc to v1.82.1 [security] ([#827](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/827)) ([66610ac](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/66610ac3c31de0ecab4957d3a80d54c06dfa9b29))
* enforce original deployment identity in auto-remediation to prevent cross-namespace mutation via prompt injection ([e125807](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e125807f9f4f36141eaae1151465b58359c68f17))
* surface Analyze errors in K8sGPT status. Fixes [#606](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/606) ([#819](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/819)) ([5ae9bfb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5ae9bfbb8f8387332b85eaad3893b4a0a31e3f86))


### Other

* **deps:** bump google.golang.org/grpc from 1.74.2 to 1.79.3 ([#805](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/805)) ([b85f719](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b85f7194c555e9868afbe651ab929befd625377f))
* **deps:** pin dependencies ([#808](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/808)) ([3012331](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3012331b702909ab76a63857f55a02a7c669c78d))
* **deps:** update docker/setup-buildx-action digest to 8d2750c ([#788](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/788)) ([ff7d6e8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ff7d6e8e7a79462fa4d532db00336a0deb1c99bd))
* **deps:** update googleapis/release-please-action digest to 5c625bf ([#812](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/812)) ([19ec482](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/19ec482bc53b99c099c2cebe8b8ca347f54f2752))
* migrate to Go 1.26 and controller-gen v0.21.0 ([#822](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/822)) ([645310e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/645310e67a0540f76c2a1dd810e918d8bab24aad))


### Docs

* update k8sgpt version to v0.4.32 in README examples ([47b9b88](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/47b9b88db3d2775a1e970ce63caabb441fa62e0a))

## [0.2.27](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.26...v0.2.27) (2026-03-28)


### Features

* default dynamicRBAC to true (opt-out instead of opt-in) ([#803](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/803)) ([8a1ecdd](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8a1ecddcf5845b4a15896d12e3af44cd62d3084f))


### Other

* **deps:** update docker/build-push-action digest to 10e90e3 ([#797](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/797)) ([d06da73](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d06da7366d843911f944b49ae9e5902c83cdcfc9))

## [0.2.26](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.25...v0.2.26) (2026-03-20)


### Features

* add deploymentLabels and deploymentAnnotations to K8sGPT CRD ([#796](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/796)) ([c5e58a8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c5e58a8404bec4bc80addf5038959c68df14f92b)), closes [#689](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/689)
* add K8SGPT_PROVIDER_REGION env var for googlevertexai backend ([#789](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/789)) ([76e6b9a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/76e6b9a88b8bfdec74bc4a987e37c548742d4786))


### Bug Fixes

* align CI Go version with go.mod to resolve build failures ([#793](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/793)) ([18216a3](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/18216a3fe90454fd574fa6ecaf96d960425134ed))
* Corrected version and appVersion in Chart.yaml ([#724](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/724)) ([#791](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/791)) ([7028c58](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7028c580e790ef3f2839f3dee2be720b319bfc6c))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#747](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/747)) ([7e37fbb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7e37fbb79048c129a99015fb2ea4dc32c9ae6027))
* move CRDs from templates/ to crds/ for proper Helm 3 lifecycle ([#802](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/802)) ([5ea296a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5ea296a67fedd19f2c56903602477ea99423f499))
* Remove --filter flags from k8sgpt serve command to resolve crashloop ([#766](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/766)) ([8315155](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8315155aa6f5d43af0fc2c66c2a5ae76ca824b2a))
* respect analysis interval when auto-remediation is disabled ([#771](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/771)) ([b94e41f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b94e41f434417bd1fa5f2c3112dddabe9fcc3f9e))
* set K8SGPT_TOP_P=0 to avoid Anthropic API rejection ([#804](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/804)) ([f9c20b9](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f9c20b9fe2f01418cdfb1ed7f3e351e436e47164))
* use 'latest' as default image tag when version is not specified ([#794](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/794)) ([98e63a0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/98e63a072679da32a0ec521bf109bcd99be1dce9))


### Other

* **deps:** replace google-github-actions/release-please-action action with googleapis/release-please-action v4 ([#782](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/782)) ([b197d74](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b197d7481ff58c20342a545bd8564ad75cd2ccaa))
* **deps:** update actions/checkout action to v6 ([#774](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/774)) ([60cb67d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/60cb67d242bf6589d04c2c281b094b000ec06630))
* **deps:** update actions/checkout digest to de0fac2 ([#773](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/773)) ([8e0762e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8e0762e26dc7a10a5b945cd9259acb82f8e2b2aa))
* **deps:** update actions/upload-artifact action to v6 ([#770](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/770)) ([160e258](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/160e258bba1015e5115c7737e9a1bbfda9097505))
* **deps:** update googleapis/release-please-action digest to 16a9c90 ([#790](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/790)) ([f98518a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f98518abf6ac5443888f44a94791fefb5b56ba44))

## [0.2.25](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.24...v0.2.25) (2026-01-09)


### Features

* Add support for custom pod labels, annotations, and security contexts ([#777](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/777)) ([249dd7f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/249dd7f4fb59b4799a76064023b28a524edcf8eb)), closes [#776](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/776)


### Docs

* add documentation for filters and optional analyzers ([#775](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/775)) ([b58dc1e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b58dc1e6111ce79efe014c71f0c52a82cf9c27d8)), closes [#685](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/685)

## [0.2.24](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.23...v0.2.24) (2025-10-12)


### Bug Fixes

* Consume ready channel to set shared ServerQueryClient for mutation controller ([#763](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/763)) ([59b230e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/59b230ee99b86db26595f5c747e1471f566c44e8))
* Log correct oldHash value when updating results ([#761](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/761)) ([db6d7cd](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/db6d7cd73dc66b7899f6826697b92cf4f39cc084))
* Pass filters as command-line arguments to k8sgpt serve command ([#762](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/762)) ([697220a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/697220a7f902bcf29bfcad18edb5934430c0dd32))


### Other

* **deps:** update actions/checkout action to v5 ([#735](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/735)) ([a2e73d2](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a2e73d2520f125eb5205a8013eb04073cb0bbe9a))
* **deps:** update actions/setup-python action to v6 ([#750](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/750)) ([cd89976](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/cd8997644613aab83a5373f57310ec782abf8b10))
* **deps:** update softprops/action-gh-release digest to aec2ec5 ([#751](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/751)) ([90a5064](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/90a50646b8b6ed5e68e7a9735a36bb44db01075a))
* missing labels ([#758](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/758)) ([0683b98](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0683b985cdf8095a64054a322407df85cadc11fd))

## [0.2.23](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.22...v0.2.23) (2025-10-03)


### Features

* add CloudEvents Sink ([#662](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/662)) ([dc619e9](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/dc619e924f5d0b5b673d844f4798da84361376f7))
* reconcile update p2 ([#727](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/727)) ([f743316](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f7433161e5b98780d3d9b5ec5a0a14fe3aca5c5d))
* sneaky little bug fix ([#757](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/757)) ([320d607](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/320d6073978c51ca2450f844c6aac415b9c9dbc2))


### Bug Fixes

* **deps:** update all non-major dependencies ([#719](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/719)) ([fb5903d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/fb5903df87e424e127efa99f694eed1f4dc5827d))
* **deps:** update all non-major dependencies ([#729](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/729)) ([7526608](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/75266085615c6a75da9b3a9c26b163d4821a4851))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#711](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/711)) ([a229d1c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a229d1cb8239985d69fbf036065d56aecbbd253c))
* service only sync necessary fields to avoid conflicts ([#731](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/731)) ([20d0332](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/20d0332d7578ca616fac7093ea5d8092f4b1c075))


### Other

* **deps:** update docker/login-action digest to 184bdaa ([#733](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/733)) ([830bffe](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/830bffe70ed0ccccd8942bc091d35233095bb69a))
* **deps:** update docker/setup-buildx-action digest to e468171 ([#723](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/723)) ([e93f87b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e93f87b3be25f6579ce290eeb30954177859fb20))


### Docs

* Improve and correct exhaustive_sample.yaml ([#738](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/738)) ([7ce3e5d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7ce3e5d9659c185e02d30fa1b8e0515e731bfb82))

## [0.2.22](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.21...v0.2.22) (2025-06-20)


### Features

* fixing the reconciliation mechanism ([#725](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/725)) ([573fac4](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/573fac498c107f8a0be82671b0e64fa687905958))

## [0.2.21](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.20...v0.2.21) (2025-06-16)


### Features

* displaying the requeue time ([#714](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/714)) ([73921bc](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/73921bcf342356852a0f084174e94fa86f2953b3))
* fixes bad increment of errors ([#721](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/721)) ([30a8e98](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/30a8e98ccb5075d62f6030864e47de033d760276))


### Bug Fixes

* **deps:** update all non-major dependencies ([#713](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/713)) ([4fafd2a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4fafd2a232b83706c6122dedb082e155b365d4ec))
* **deps:** update k8s.io/utils digest to 4c0f3b2 ([#712](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/712)) ([90cc10c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/90cc10c6c5f6ea3171e10d35370685fdd5ab8aa8))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#694](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/694)) ([c362bea](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c362bead476489a8da7534728f8fed142b505d7d))


### Other

* added analysis interval ([#722](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/722)) ([91be089](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/91be0892ed5dede19763bebe1574bd1c834ece7a))
* **deps:** update softprops/action-gh-release digest to 72f2c25 ([#718](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/718)) ([4cb1c8d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4cb1c8df10fe7957fc40863055749e6928a2bead))
* **deps:** update softprops/action-gh-release digest to d5382d3 ([#716](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/716)) ([275a756](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/275a7568a277a03e5643b645df0ed48b595bca02))

## [0.2.20](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.19...v0.2.20) (2025-06-02)


### Features

* interval ([#706](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/706)) ([4f6d7f1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4f6d7f1f8a7b3b095dcd7a082fa5a86e1a3ef07f))


### Bug Fixes

* **deps:** update module github.com/go-logr/logr to v1.4.3 ([#708](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/708)) ([160df4f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/160df4f80bbcf21d9fd371aca8f33b52987224f1))


### Other

* **deps:** update docker/build-push-action digest to 2634353 ([#705](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/705)) ([a7afbf1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a7afbf1deb08987207d532f083d000b052f40bc1))

## [0.2.19](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.18...v0.2.19) (2025-05-27)


### Bug Fixes

* **controller:** add retry logic to CreateOrUpdateResult ([#704](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/704)) ([05f87ca](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/05f87ca1ec0663d240752c793c5166eed05453c9))
* **deps:** update all non-major dependencies to v0.33.1 ([#595](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/595)) ([5360bf0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5360bf0116842cba882e1038403142d6caecfeb9))
* **deps:** update module google.golang.org/grpc to v1.72.2 ([#702](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/702)) ([7eb9276](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7eb9276f5e90753acdb2b5ee669bf9413dda67c8))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#692](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/692)) ([7b08ce4](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7b08ce43778dacea55eff35c404242baa0ee61bf))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#694](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/694)) ([bfd30c5](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/bfd30c558fa5c57f137788384e3a6c6dcca1343f))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.21.0 ([#701](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/701)) ([0beb2cf](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0beb2cfcaa6686be92ab3ca48f44ea4f6a892304))


### Other

* **deps:** update docker/build-push-action digest to 1dc7386 ([#697](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/697)) ([30eaf25](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/30eaf2533096092a4b904ca065d8ac3b108a621d))

## [0.2.18](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.17...v0.2.18) (2025-05-15)


### Features

* logger ext ([#687](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/687)) ([b3cb224](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b3cb2244a5ef98743882226efb2a78f39a3b4315))


### Bug Fixes

* **deps:** update k8s.io/utils digest to 0f33e8f ([#684](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/684)) ([4388c22](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4388c22b3e1a299781b8a527512bca9616d2b516))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#646](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/646)) ([9f4d4a0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9f4d4a034b0064fd4e4f7fd363c57432337f4b0f))


### Other

* **deps:** bump golang.org/x/net from 0.33.0 to 0.38.0 ([#667](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/667)) ([e29e47d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e29e47d5562116b3b69904990fa92be4fb471806))
* **deps:** update actions/setup-go digest to d35c59a ([#688](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/688)) ([9cc1170](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9cc1170b70276c26e80fcfc4715f6fef23ce8f7c))
* renovate all minor patch v2 ([#693](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/693)) ([bc98cab](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/bc98cabc26430b9910c5ad3279ee61335168dc0e))

## [0.2.17](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.16...v0.2.17) (2025-05-01)


### Features

* add result object namespace to the k8sgpt_number_of_results and k8sgpt_number_of_results_by_type metrics ([#681](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/681)) ([ad791b4](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ad791b437dbf986f16a1b872b661163532583773))
* adding optional annotations to the controller manager ([#682](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/682)) ([0220b5f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0220b5f946d892dc2772abed092951236d392689))
* enable result logging in a helm chart ([#676](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/676)) ([9b30529](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9b30529a7a4d9afcc23d6e46bdf5a94fdfb6764b))


### Other

* **deps:** update actions/setup-python digest to a26af69 ([#674](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/674)) ([3f41af7](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3f41af7d1b02a5f4d6b64f1f1822d880473dfcdc))

## [0.2.16](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.15...v0.2.16) (2025-04-30)


### Features

* adding new analyzer permissions ([#672](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/672)) ([a0ce777](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a0ce7778cc4bb01a6e5168eebe3827c91d0f6e59))


### Other

* **deps:** update docker/build-push-action digest to 14487ce ([#675](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/675)) ([33be4f5](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/33be4f5c19e394d5a8bd321fcf8c20a111775d51))
* fixed uninitialised annotations ([#679](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/679)) ([8833fc8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8833fc8c80907e65bf9e1067d9bb53467c509f9a))

## [0.2.15](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.14...v0.2.15) (2025-04-23)


### Other

* fixing issue with non-auto remediation loop failure ([#670](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/670)) ([155ebad](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/155ebad889e29e2ec817dca8bc34cb6c63b29263))

## [0.2.14](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.13...v0.2.14) (2025-04-21)


### Features

* add 'customrest' to backend options in CRD ([#666](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/666)) ([506b609](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/506b609b6636dc5090f653bbf8d5f93f2161857e))
* Add imagePullPolicy for K8SGPT instances ([#664](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/664)) ([0480d10](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0480d10db9b9b131c2d23e2e2d612e1771383c99))


### Other

* **deps:** update actions/upload-artifact digest to ea165f8 ([#587](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/587)) ([382ae07](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/382ae0723e54f4e83d88af4c094ba911f00f360a))
* **deps:** update softprops/action-gh-release digest to da05d55 ([#668](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/668)) ([52bd4b8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/52bd4b8f8ea753fb008177669dffe3947b803239))

## [0.2.13](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.12...v0.2.13) (2025-04-11)


### Features

* fix broken reconcile ([#659](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/659)) ([7046901](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/704690115e54f493500194405a268a1b28c23b31))

## [0.2.12](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.11...v0.2.12) (2025-04-11)


### Features

* irsa missing from crd chart ([#657](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/657)) ([3b5ccd8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3b5ccd8fb74301329634fc89d8d69e4bd46b807e))

## [0.2.11](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.10...v0.2.11) (2025-04-07)


### Bug Fixes

* **deps:** update k8s.io/utils digest to 1f6e0b7 ([#636](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/636)) ([86bbe1b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/86bbe1b2f3bae11e550b8b400531b5e157a5bf97))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#614](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/614)) ([edbb6a1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/edbb6a1b92135bcb6be289efe551db1f3d538359))
* irsa linking ([#650](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/650)) ([7c0fa91](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7c0fa919d97eb3204fe0ee11289f8bfc5b8638d0))


### Other

* demo-sh ([#641](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/641)) ([258d32e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/258d32eae9cddfda30ddbb8d31c41ed38ba11980))
* **deps:** update actions/checkout digest to 11bd719 ([#544](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/544)) ([b12773c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b12773c1a947d3d6645ad507f342706aa2d22ddd))
* **deps:** update actions/setup-go digest to 0aaccfd ([#628](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/628)) ([364439d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/364439d12c4e78ec983e571579e54f04e4aa6dd5))
* **deps:** update actions/setup-python digest to 8d9ed9a ([#637](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/637)) ([c632e46](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c632e46ee2f9d1d07be072d942037254287d2dd5))
* **deps:** update azure/setup-helm digest to b9e5190 ([#618](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/618)) ([d79f9ff](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d79f9ff1e9b9a4ce108788d07ecc0f76020b7dce))
* **deps:** update docker/build-push-action digest to 471d1dc ([#601](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/601)) ([e15e7d0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e15e7d0d45de2994b0275f995a6571bededc57ab))
* **deps:** update softprops/action-gh-release digest to c95fe14 ([#598](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/598)) ([94dcdcb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/94dcdcbed7019a6906b138ea59d372f72b899db7))
* local example interplex ([#640](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/640)) ([178615e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/178615e6c252b01b5969c165a8907ac2979ab3c6))
* updated demo.sh ([#645](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/645)) ([1d1340a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1d1340aed362347d5b55076299932ef696961d54))

## [0.2.10](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.9...v0.2.10) (2025-03-20)


### Features

* moved to programmatic k8sgpt deployment role binding ([#633](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/633)) ([9a13580](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9a1358061c09cf26e102522cc3fdf8fce9c9ae8a))
* updated to kubebuilder v4 to enable new kubebuilder resource creation ([#632](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/632)) ([9fd4711](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9fd471159b15cc7ecb22a987f484eb2bc3e1fdee))


### Other

* **deps:** update docker/login-action digest to 74a5d14 ([#625](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/625)) ([cb7230e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/cb7230e79ce64f7d0a2bcd31dc0a9bcced366292))
* **deps:** update docker/setup-buildx-action digest to b5ca514 ([#620](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/620)) ([2930e2c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2930e2c9ca5bdf88eabb516c90c8a08c2584f1b0))
* readme update ([#630](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/630)) ([6877add](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6877add8ee79de6c1ba64aabe1d18ba0081330a4))
* small debug improvements ([#629](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/629)) ([620ee4b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/620ee4bc0f923bafbce72b90139edd0d469108d1))

## [0.2.9](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.8...v0.2.9) (2025-02-14)


### Features

* updated helm chart ([#616](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/616)) ([e710b67](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e710b67cc037e5d870f306f978e1ce147fd110d3))

## [0.2.8](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.7...v0.2.8) (2025-02-14)


### Features

* auto remediation ([#615](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/615)) ([4693cf6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4693cf69c32001dba8668cea6f143f9c6c2f4d3d))


### Bug Fixes

* **deps:** update module gopkg.in/yaml.v2 to v3 ([#597](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/597)) ([33b81ea](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/33b81ea238fba2ea3448439aa7caa9489e2cf6d0))

## [0.2.7](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.6...v0.2.7) (2025-02-13)


### Features

* auto remediation title ([#612](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/612)) ([e6661d9](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e6661d97b9d2ca5799c92c4e2e559b5d9f8d28b0))
* renamed to similarity requirement for scoring ([#609](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/609)) ([b564264](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b56426451947d39b7985bd0fb77faf34ad663593))


### Other

* **deps:** update actions/setup-go digest to f111f33 ([#604](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/604)) ([324e6cc](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/324e6ccc7f4228249b99585751fb3068cf642225))
* **deps:** update actions/setup-python digest to 4237552 ([#605](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/605)) ([17e048c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/17e048cac2682d6412e0fea13077b13923166f8a))
* **deps:** update docker/setup-buildx-action digest to f7ce87c ([#608](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/608)) ([a2068d7](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a2068d7840c1283b6991ce1e5d25d6c509a88cc3))
* fix readme ([#611](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/611)) ([9b37e4f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9b37e4ff64ab0cffd3deef17bd7755f59e09e6bf))

## [0.2.6](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.5...v0.2.6) (2025-01-27)


### Features

* Add Resource Configuration Options to K8sGPT CRD ([#591](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/591)) ([8184876](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8184876f0a2f8cdd513adba0edad1a0444f5247a))
* added functionality for emitting results into the k8sgpt-operator log ([#589](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/589)) ([9826bff](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9826bff8664a3b6372d344a6d7da3fa98b840882))


### Bug Fixes

* **deps:** update k8s.io/utils digest to 24370be ([#556](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/556)) ([49a2b6e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/49a2b6e8e21e3e6c968082e302e4a3e467908a62))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.22.1 ([#590](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/590)) ([ce604d9](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ce604d9c0d4e09a7621f0a9177c775146d221d63))
* **deps:** update module github.com/onsi/gomega to v1.36.2 ([#593](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/593)) ([6db7ba8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6db7ba87371b8cd6962eda1608676bf3bc23227d))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#582](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/582)) ([3c145ba](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3c145ba95317513c3905cee11387241e43571023))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#596](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/596)) ([a56af1b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a56af1b92db35f9538b7112ee7e53711fec9368c))


### Other

* **deps:** update anchore/sbom-action action to v0.17.9 ([#580](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/580)) ([9e36a6e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9e36a6e0f9ca3fd940c060128f639fc5ec17a23a))
* **deps:** update docker/build-push-action digest to b32b51a ([#559](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/559)) ([4172ea7](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4172ea7dfc55a5b755b34c47677a5eef7083d275))
* **deps:** update docker/setup-buildx-action digest to 6524bf6 ([#583](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/583)) ([d2b341b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d2b341bbd1008e0de08847da68cc0858275ce8e2))
* **deps:** update softprops/action-gh-release digest to e7a8f85 ([#554](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/554)) ([0ad51d9](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0ad51d99e4ef6815118db1adef91bc8fe27cd7dd))

## [0.2.5](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.4...v0.2.5) (2024-12-19)


### Features

* fix secret caching ([#575](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/575)) ([ad735b6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ad735b60245faf8f9bd985ee6e1b7ddfadaeb6d8))
* fixes missing data by type ([#585](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/585)) ([a1426b7](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a1426b79933858c75eec7ed5ddf4bdbe4bda2955))


### Bug Fixes

* **deps:** update module github.com/onsi/ginkgo/v2 to v2.22.0 ([#551](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/551)) ([9193c06](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9193c06522442d8841dd8128798fda03318abb84))
* **deps:** update module github.com/onsi/gomega to v1.36.1 ([#576](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/576)) ([bd960a8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/bd960a8b763cc2920db6dc726be15a12318fc3a7))
* **deps:** update module google.golang.org/grpc to v1.69.0 ([#581](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/581)) ([b7cba19](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b7cba1905b4b40b9600199e41458df080c537b9d))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#569](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/569)) ([cd1bff6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/cd1bff6c2642dfc0f2a7378961e4edf22173b9ce))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#572](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/572)) ([907a410](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/907a4109137a3815b5c291e6f7aba4b326ad55de))
* spelling fix ([#577](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/577)) ([83959b2](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/83959b2fa8b2c7b6639e637d4a15bf456b7f4424))


### Other

* **deps:** update actions/setup-go digest to 3041bf5 ([#579](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/579)) ([5de88b5](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5de88b5c26637b7f23f535d836f9d9e894797f37))
* **deps:** update actions/setup-go digest to 41dfa10 ([#547](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/547)) ([b36ec89](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b36ec89e4068f3efe162609a358e60454bbcff6f))
* **deps:** update helm release interplex to v1 ([#573](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/573)) ([7f55b2a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7f55b2a5af97a4b3ff337e6bb491cfccc31fe09b))
* updated to support rbac-proxy ([#578](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/578)) ([788bffc](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/788bffcf7efffce9c0ae127a2f2a0ac44d1af3cb))

## [0.2.4](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.3...v0.2.4) (2024-12-09)


### Features

* deploy interplex ([#570](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/570)) ([9343781](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9343781b6acd0930f9dd80a5ea5748cf2d43a1a3))


### Bug Fixes

* **deps:** update module github.com/stretchr/testify to v1.10.0 ([#564](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/564)) ([8801fd1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8801fd1d6e95b8fcabc67a80aa2920871c520384))
* **deps:** update module google.golang.org/grpc to v1.68.1 ([#568](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/568)) ([1d0420a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1d0420a34eb902dae9cd9b5b9fd84f5a83b4da1b))

## [0.2.3](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.2...v0.2.3) (2024-12-05)


### Features

* updated k8sgpt crd ([#565](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/565)) ([32c92ef](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/32c92ef01784a327142a4370bf177286b2ece7b7))

## [0.2.2](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.1...v0.2.2) (2024-12-05)


### Bug Fixes

* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/protocolbuffers/go to v1.35.2-20241118152629-1379a5a1889d.1 ([#562](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/562)) ([ddb6d0b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ddb6d0b4f66fce463c66abed4feabeddbad214d8))


### Other

* **deps:** update dependency go to v1.23.4 ([#560](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/560)) ([1ae0540](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1ae05405c358d18b4a99913f1159b0dd508c54bc))

## [0.2.1](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.2.0...v0.2.1) (2024-12-03)


### Features

* add watsonx ai provider ([#482](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/482)) ([bf65ff4](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/bf65ff4878a90015dba6ffd9775d7e69cc99c81e))
* adjust spec.template.spec.securityContext ([#465](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/465)) ([e92a69f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e92a69fd14d759b0b33cad11458164312b10fbf3))
* fixes breaking change with missing service account ([#561](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/561)) ([63dfa38](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/63dfa38102cd67f65ed52eec7591aa1bfe82d181))


### Bug Fixes

* add providerId, maxTokens and topk to ai spec ([#545](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/545)) ([771acbe](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/771acbe1649e6c39455f9efa1898feb6ee68b316))
* change backOff default enabled value to false ([#541](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/541)) ([2abd0e7](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2abd0e7f7e3e9b9f910713d71003f78e679429f8))
* **deps:** update k8s.io/utils digest to 49e7df5 ([#511](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/511)) ([ce39f4e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ce39f4e163f33d781d363bfcc53973db6b9bf54b))
* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/protocolbuffers/go to v1.35.1-20240920204244-7a91c8620515.1 ([#532](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/532)) ([b359b45](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b359b45917c9e0e4d9270336052f0468d9e3af51))
* **deps:** update module github.com/onsi/gomega to v1.36.0 ([#552](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/552)) ([eaf6456](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/eaf6456eff7317c37a3716801fcd3231f9291caf))
* **deps:** update module github.com/prometheus/client_golang to v1.20.4 ([#509](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/509)) ([5081c1c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5081c1ce70d48a0c50d9665679627de5439661ac))
* **deps:** update module github.com/prometheus/client_golang to v1.20.5 ([#538](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/538)) ([3fc3476](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3fc34765e1c32694b683d3e783823432f0f4fc10))
* **deps:** update module google.golang.org/grpc to v1.66.0 ([#505](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/505)) ([a6dd63c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a6dd63c27af2bfb3930c9eb9615946387f258c0e))
* **deps:** update module google.golang.org/grpc to v1.67.1 ([#524](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/524)) ([70ada57](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/70ada577a939bd389219a92f123979d6e6b9b59b))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#507](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/507)) ([5051582](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5051582b692c618b118c3595d20ec762d3bcbe9b))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#516](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/516)) ([2a4b37a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2a4b37aab480c735fa62986e2546cbf9a995f874))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#523](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/523)) ([565a373](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/565a373b7bd55791c6fb64375dc1577026ac518a))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#526](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/526)) ([6dba661](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6dba661ce6bbf6be14edbfb457c0a5d56d7dc17b))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#534](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/534)) ([0727ec6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0727ec62e6befcfb7fb4f323d516ccd38b4accd9))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#542](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/542)) ([1efe267](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1efe2677e9d4863a4c1846a3ebc5e428115b0812))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#543](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/543)) ([e7403e1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e7403e138ae289f48a8e4c04047a025db16cb13d))


### Other

* **deps:** update actions/checkout digest to eef6144 ([#529](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/529)) ([a3102ed](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a3102ed947746ab24d8d413717222cbce27852b3))
* **deps:** update actions/setup-python digest to 0b93645 ([#548](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/548)) ([7dfba05](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7dfba058f1e811f7bd3f031d52581011015b69d1))
* **deps:** update actions/upload-artifact digest to 604373d ([#530](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/530)) ([49099ee](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/49099ee5dc116a22f526f6a16e71346bd4f7856a))
* **deps:** update actions/upload-artifact digest to b4b15b8 ([#531](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/531)) ([ed0d7b0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ed0d7b0fc163d7a346e467ab36df4851845c1679))
* **deps:** update anchore/sbom-action action to v0.17.2 ([#497](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/497)) ([8886c20](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8886c2033b5dde981457849d3db5e3071b17c534))
* **deps:** update anchore/sbom-action action to v0.17.3 ([#533](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/533)) ([f41a4f8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f41a4f8e561d114f0a3f6d4c678d033147be36f3))
* **deps:** update anchore/sbom-action action to v0.17.5 ([#539](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/539)) ([c53a1be](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c53a1be17d4a24a34a4145d47470892f22dcede3))
* **deps:** update anchore/sbom-action action to v0.17.8 ([#549](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/549)) ([c5b780b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c5b780b8acea185f7cbdcde91ec8b6488f1e1d7d))
* **deps:** update dependency go to v1.23.2 ([#522](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/522)) ([d1567e7](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d1567e75e4b3174e97d2cec02666f609c0f8afd6))
* **deps:** update dependency ubuntu to v24 ([#518](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/518)) ([8f5ffd2](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8f5ffd27f6ad403b9b3637bec19a5ce2b6692d48))
* **deps:** update docker/build-push-action digest to 4f58ea7 ([#519](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/519)) ([2772967](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/27729672028e555eb13221c3079e5535c923bf96))
* **deps:** update docker/build-push-action digest to 5cd11c3 ([#491](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/491)) ([1f11912](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1f1191242274baec5ba91a42ec6a24f63b085a21))
* **deps:** update docker/setup-buildx-action digest to 8026d2b ([#525](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/525)) ([5ea370c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5ea370c5e9dfa3be329d22cb82289aaa1eed92a7))
* **deps:** update docker/setup-buildx-action digest to c47758b ([#527](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/527)) ([8db06aa](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8db06aa19a3c546c7f7d00319eedcc8f3eebe9ec))
* fix readme of missing namespace ([#557](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/557)) ([50d7e81](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/50d7e81d3421af814b7a96f57bc115186310368b))
* update readme ([#514](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/514)) ([800f0db](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/800f0db49d7a930e1e92e60b64ef3e50e580e018))

## [0.2.0](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.1.7...v0.2.0) (2024-09-23)


### ⚠ BREAKING CHANGES

* updating/buf dependencies ([#513](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/513))

### Features

* add proxysettings for azureopenai and openai ([#415](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/415)) ([7e7769c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7e7769c4cc7ecdcbd74c5f2f58b6b85fe00b04b0))
* rework controllers logic & add some simple tests ([#498](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/498)) ([460e6ff](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/460e6ff9422e2d46b3dc5c0e1be51af4c517cf2f))
* supporting new schema refactor ([#494](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/494)) ([6c01390](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6c01390c5e3a0e61d487357ba0e408b6da45178c))
* updating/buf dependencies ([#513](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/513)) ([f60b654](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f60b6543cef905ba9343be6a6719e1c19c28989f))


### Bug Fixes

* **deps:** update k8s.io/utils digest to 702e33f ([#501](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/501)) ([499b71f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/499b71f5f6b4d4a42b67919407eada35e9d8f850))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.20.2 ([#493](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/493)) ([bd47980](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/bd47980d1f9c5953aeb67f736a9ead21a33c01cb))
* **deps:** update module github.com/onsi/gomega to v1.34.2 ([#483](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/483)) ([5367ef5](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5367ef5a3354cc3a570ff1652385e70af797237f))
* **deps:** update module github.com/prometheus/client_golang to v1.20.2 ([#500](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/500)) ([87754bc](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/87754bc6a7b9664f5c97370c1e85a60e90472c3d))
* **deps:** update module github.com/prometheus/client_golang to v1.20.3 ([#508](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/508)) ([438c1ee](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/438c1eeaaa4792f65d815fdc3ff186f16fc14766))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#506](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/506)) ([8cd2450](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8cd2450a4f251cc7f8f5b431fba6c2b79f0e70d2))


### Other

* buf dependencies ([#512](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/512)) ([a2a67e1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a2a67e1cde9e663f992cba845f1fae9b91843c88))
* **deps:** update actions/checkout digest to 692973e ([#457](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/457)) ([e71cd1c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e71cd1ce8146505b5daad6d7e0c6aec73920d618))
* **deps:** update actions/setup-go digest to 0a12ed9 ([#467](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/467)) ([57c6fa3](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/57c6fa376532508015df80dcb52b2056f831ef1b))
* **deps:** update actions/setup-python digest to f677139 ([#504](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/504)) ([ca4828b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ca4828b291a42a1b5c8ee1e5d490d5b129a9d385))
* **deps:** update actions/upload-artifact digest to 5076954 ([#490](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/490)) ([8cacbaf](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8cacbafa7b049d90f30ed8694ba179d79d2de4c2))
* **deps:** update golang docker tag to v1.23 ([#499](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/499)) ([c33575d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c33575d98042174597b73ef648705caf3d76d201))
* this allows local mode development without deploying out a dummy deployment, instead using k8sgpt locally ([#495](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/495)) ([2e1e599](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2e1e5990181610e3e0b8ac6e99dbb8c4baff9147))

## [0.1.7](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.1.6...v0.1.7) (2024-08-05)


### Features

* support IRSA and Pod Identities for Amazon Bedrock ([#454](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/454)) ([c3573e8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c3573e8313457f6b5280514c06d7b62a79440c62))


### Bug Fixes

* **deps:** update k8s.io/utils digest to 18e509b ([#469](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/469)) ([41b2a1d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/41b2a1db4fdd6ae26f2269a631ceb4368f99a3f7))
* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/protocolbuffers/go to v1.34.2-20240406062209-1cc152efbf5c.2 ([#456](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/456)) ([5d1593a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5d1593a54da5a8e80f46fc5d5bb455b90d116766))
* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/protocolbuffers/go to v1.34.2-20240720172138-1b9bcd834f17.2 ([#471](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/471)) ([8939c10](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8939c10b27f494ce30e725b3fcfefc1b6eb8b7c6))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.19.1 ([#484](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/484)) ([b690d64](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b690d64aa02d0c3f9afd4007c1eb91e032686cfb))
* **deps:** update module google.golang.org/grpc to v1.65.0 ([#461](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/461)) ([8598824](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/85988244633bccebcd7bd665b36e6526f9153c04))


### Other

* **deps:** update actions/setup-python digest to 39cd149 ([#468](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/468)) ([ce170b1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ce170b1f1184ae584a7d546bc8b8e3798d49d7c4))
* **deps:** update actions/upload-artifact digest to 0b2256b ([#463](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/463)) ([cf791ce](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/cf791cebabff1867339c607531851496c9d09616))
* **deps:** update actions/upload-artifact digest to 89ef406 ([#488](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/488)) ([b490109](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b490109640492324b9d3dcc7546bf8fcb194db8a))
* **deps:** update anchore/sbom-action action to v0.16.0 ([#448](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/448)) ([82d497f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/82d497fadf45e55343cf5e96e1af7030a393abf7))
* **deps:** update anchore/sbom-action action to v0.16.1 ([#466](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/466)) ([62418c0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/62418c0ac47607fdbb1d49c0f1489599e6da346d))
* **deps:** update anchore/sbom-action action to v0.17.0 ([#472](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/472)) ([13f14a6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/13f14a6fd224791ac99076bb931358e905a1db5d))
* **deps:** update docker/build-push-action action to v6 ([#458](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/458)) ([5700a8e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5700a8e1766b78a05b27d461f6d96f2c53434a21))
* **deps:** update docker/build-push-action digest to 1556069 ([#455](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/455)) ([bff8d4f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/bff8d4f97239667375180471d21f777552e8d750))
* **deps:** update docker/build-push-action digest to 1a16264 ([#460](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/460)) ([524e4ab](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/524e4abd2bae0a7cd2329ff7c4285301132b416c))
* **deps:** update docker/build-push-action digest to 1ca370b ([#470](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/470)) ([126341e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/126341eb01aac5afc95cf15d62e428b3f80c4140))
* **deps:** update docker/build-push-action digest to 5176d81 ([#476](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/476)) ([ed801cb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ed801cb852381288af623ea04e4f31d110e76f23))
* **deps:** update docker/login-action digest to 9780b0c ([#477](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/477)) ([d346bc7](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d346bc73e478e0e7d0917d17c06cfeedb301f0f2))
* **deps:** update docker/setup-buildx-action digest to 4fd8129 ([#462](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/462)) ([60dd602](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/60dd6029c2687032f6bd6ddfa8c682313f801611))
* **deps:** update docker/setup-buildx-action digest to 988b5a0 ([#486](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/486)) ([44244b3](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/44244b38a9751175823b7ed609dbe834511bcde5))
* **deps:** update docker/setup-buildx-action digest to aa33708 ([#478](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/478)) ([08f351e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/08f351e1cefad20ce090340d9c55df9774ab0140))
* **deps:** update softprops/action-gh-release digest to c062e08 ([#438](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/438)) ([a91b83b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a91b83b76c0f8da5a8552db32b284753ab5d250a))

## [0.1.6](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.1.5...v0.1.6) (2024-06-06)


### Features

* add new RBAC configuration for k8sgpt ([#434](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/434)) ([2d5954c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2d5954c4e622a01bf0215ca1cdcb3a5d4a5c3ecb))


### Bug Fixes

* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/grpc/go to v1.4.0-20240406062209-1cc152efbf5c.1 ([#451](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/451)) ([389bc71](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/389bc713726702041deeb8dff59337127b361ffb))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.19.0 ([#428](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/428)) ([0472732](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/04727326c4d95b715ef2cfe8ef8b64da52cb47a0))


### Other

* **deps:** update actions/checkout digest to a5ac7e5 ([#443](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/443)) ([9f6edab](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9f6edab8038ccec65f5812d71abf6999537305ce))
* **deps:** update docker/login-action digest to 0d4c9c5 ([#450](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/450)) ([144485e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/144485e6eaa10aa5bf63d33ec4b4d831ff766401))

## [0.1.5](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.1.4...v0.1.5) (2024-05-22)


### Bug Fixes

* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/grpc/go to v1.3.0-20240406062209-1cc152efbf5c.3 ([#431](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/431)) ([1071f80](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1071f80396ddda619b31fdac4507b92dd0881c8c))
* **deps:** update module github.com/prometheus/client_golang to v1.19.1 ([#442](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/442)) ([3d895b0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3d895b04a6ab89062015ef521f6715c7d8c56c64))
* **deps:** update module google.golang.org/grpc to v1.64.0 ([#445](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/445)) ([f73dc92](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f73dc926bd8f7a7aa027c023f685d2ea2e87e0d3))
* rollback namespace bug ([#449](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/449)) ([74fd8b6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/74fd8b6e2552b2d7c1135450f361fb64be10334c))


### Other

* **deps:** update actions/checkout digest to 44c2b7a ([#440](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/440)) ([98d8fbf](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/98d8fbfd47de54626c0410f45be4f425e045f90f))
* **deps:** update google-github-actions/release-please-action digest to e4dc86b ([#444](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/444)) ([f6b7ba5](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f6b7ba5c4e063c319a7e3ce7444d366fe29f544f))

## [0.1.4](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.1.3...v0.1.4) (2024-05-07)


### Bug Fixes

* change deployment image reconciling ([#348](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/348)) ([6633529](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6633529af55e9b928ea06f22b5a414b7ca1da528))
* **deps:** update controller-gen version to 0.14.0 ([#395](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/395)) ([4816c24](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4816c245abc153db14c8d3a9203438ae483735d5))
* **deps:** update k8s.io/utils digest to 0849a56 ([#425](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/425)) ([a72a4f9](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a72a4f9d9fe66a88be6864dc37f1baa167e285b7))
* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/grpc/go to v1.3.0-20240406062209-1cc152efbf5c.2 ([#404](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/404)) ([9172165](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/917216593810e4cc68a958554faf5c50cffc714f))
* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/protocolbuffers/go to v1.33.0-20240406062209-1cc152efbf5c.1 ([#405](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/405)) ([f46c934](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f46c93479cd38c3ebc138cee39216452ec70e195))
* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/protocolbuffers/go to v1.34.0-20240406062209-1cc152efbf5c.1 ([#432](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/432)) ([ec9c6e9](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ec9c6e95eed8e9052b2cd879ae4592948ed61b55))
* **deps:** update module github.com/onsi/gomega to v1.33.0 ([#417](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/417)) ([2eae459](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2eae459132cec106a7b7933e419f91269e9fd8eb))
* **deps:** update module github.com/onsi/gomega to v1.33.1 ([#430](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/430)) ([fbd2c97](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/fbd2c97e02b9971997617e42db039b5227881bbb))
* **deps:** update module google.golang.org/grpc to v1.63.2 ([#409](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/409)) ([5593915](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/55939154eb94df836f181c0397980309ddb34b07))
* **deps:** update module k8s.io/utils to v0.0.0-20240502163921-fe8a2dddb1d0 ([#436](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/436)) ([480a67b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/480a67b047e83b149e50fa11c115d113a9fd7d7f))


### Other

* **deps:** bump golang.org/x/net from 0.21.0 to 0.23.0 ([#418](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/418)) ([4b4a4e5](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4b4a4e5ef53b0e70af42dafe31a53837b1c068b7))
* **deps:** update actions/checkout digest to 0ad4b8f ([#422](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/422)) ([1f0a475](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1f0a475fd74a1fc8b9b95f742cdc4170e936de7c))
* **deps:** update actions/setup-go digest to cdcb360 ([#435](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/435)) ([c5da7b8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c5da7b894b31414379c5868d25af8c34bfd072c6))
* **deps:** update actions/upload-artifact digest to 1746f4a ([#416](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/416)) ([c318962](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c318962e4ce24abc957ccdf372d18969ee39c314))
* **deps:** update actions/upload-artifact digest to 6546280 ([#423](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/423)) ([0ff36f5](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0ff36f5b3a03b577f4c37b49a35256f29b5cd8ee))
* **deps:** update anchore/sbom-action action to v0.15.11 ([#427](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/427)) ([2013ed8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2013ed847e1d380a528bbe827323b52db5f1a37e))
* **deps:** update azure/setup-helm digest to fe7b79c ([#413](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/413)) ([8d3aeb1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8d3aeb1b5fe7c413469c94f1d78e488ba3c734de))
* **deps:** update docker/setup-buildx-action digest to d70bba7 ([#408](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/408)) ([f2e2da6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f2e2da6b7d254e054210da1078ed35f5541d4b6d))
* **deps:** update helm/kind-action action to v1.10.0 ([#424](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/424)) ([2db7a71](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2db7a715f27af2a6c8e3e19440cc1e307d05c6dd))

## [0.1.3](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.1.2...v0.1.3) (2024-04-04)


### Bug Fixes

* **deps:** update module github.com/onsi/ginkgo/v2 to v2.17.1 ([#384](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/384)) ([9168561](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/916856132989e159545df770024fceb1bc8e9881))
* **deps:** update module google.golang.org/grpc to v1.63.0 ([#401](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/401)) ([d1b5cbf](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d1b5cbf517f9e8e5c2fd78088863a93813d9dab0))


### Other

* **deps:** update actions/setup-python digest to 82c7e63 ([#387](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/387)) ([ae46b74](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ae46b74716805ae74fba22616c78d061cc853d5b))
* **deps:** update anchore/sbom-action action to v0.15.10 ([#388](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/388)) ([a6e6070](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a6e607006bae0f356e29fc921db3898a7991f9d6))
* **deps:** update gcr.io/kubebuilder/kube-rbac-proxy docker tag to v0.16.0 ([#396](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/396)) ([8bf0f7a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8bf0f7a9664eabe95075d59974df0312f9a7238a))
* small update to fix linter ([#403](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/403)) ([7078643](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7078643c0db10d6ad426955a8cfacb7c1c24762c))

## [0.1.2](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.1.1...v0.1.2) (2024-03-28)


### Features

* bedrock support ([#389](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/389)) ([796f212](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/796f212a87cd03f147b82fb282fa5cbb6ac38d19))
* create GrafanaDashboard CR for GrafanaOperator ([#322](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/322)) ([e4391ab](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e4391abc5fd696bce20222f8d3c7689a56ab2efd))


### Bug Fixes

* **deps:** update kubernetes packages to v0.29.3 ([#383](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/383)) ([18702e8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/18702e8df077d1144f4d8e52ece83d89432a02fc))
* **deps:** update module github.com/onsi/gomega to v1.32.0 ([#385](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/385)) ([8b0a4bb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8b0a4bb14c57251920e6777fd372d5da23030952))


### Other

* **deps:** update docker/build-push-action digest to 2cdde99 ([#381](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/381)) ([90dd29d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/90dd29dcf840b0fec438e1d57ea231efd2fceba0))
* **deps:** update docker/login-action digest to e92390c ([#377](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/377)) ([9e798f0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9e798f0611dacec288d914c6519ca660e58040f0))
* **deps:** update docker/setup-buildx-action digest to 2b51285 ([#380](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/380)) ([8a2608b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8a2608b045a4427940cb17ae90c77833679a3fae))
* **deps:** update softprops/action-gh-release digest to 9d7c94c ([#376](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/376)) ([14cffb0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/14cffb06ebaa636b7fda792e5dc3510ed6888529))

## [0.1.1](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.1.0...v0.1.1) (2024-03-14)


### Bug Fixes

* add kubeconfig field in helm chart crd template ([#345](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/345)) ([807a318](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/807a318c4ce0b389507739d7b5f95decb347ec28))
* add prometheus metric label "k8sgpt" ([#364](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/364)) ([4deaf1f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4deaf1f6d48ac924a2995d33307dde5d394b515e))
* **deps:** update k8s.io/utils digest to 4693a02 ([#374](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/374)) ([9557fae](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9557fae63eeca021b3d0519d5159b812b3cd2f36))
* **deps:** update kubernetes packages to v0.29.2 ([#343](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/343)) ([7a957e7](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7a957e7221b032bdcd9fdce1d24dbc70ae496e41))
* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/grpc/go to v1.3.0-20240128172516-6bf6a55ff115.2 ([#333](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/333)) ([de1a15a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/de1a15ae2e618b6ba960edb64c6ebf5b3aaa69e0))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.16.0 ([#366](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/366)) ([9594462](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/95944620ffcbf570201657d400e414e2a33ff169))
* **deps:** update module github.com/prometheus/client_golang to v1.19.0 ([#360](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/360)) ([f754f25](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f754f25ba982b040531ff897d337e1d212cd0128))
* **deps:** update module github.com/stretchr/testify to v1.9.0 ([#365](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/365)) ([fb4ed99](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/fb4ed990f52535aaafe01f05c37db6a567631616))
* **deps:** update module google.golang.org/grpc to v1.61.1 ([#342](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/342)) ([29106a2](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/29106a233ea88f5b94cb950a1083cb3182abd692))
* **deps:** update module google.golang.org/grpc to v1.62.0 ([#354](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/354)) ([403c6e3](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/403c6e3bf05bd2b1caf045dac8d04ddb31410612))
* **deps:** update module google.golang.org/grpc to v1.62.1 ([#368](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/368)) ([4a90208](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4a90208dcb147eb30052b0e686d85f8d0556cc64))
* respect the anonymize value from CR during initialisaiton ([#332](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/332)) ([f604212](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f604212ac3ba285b8eee9e6c14c7805fb08c4c48))


### Other

* **deps:** update actions/upload-artifact digest to 5d5d22a ([#337](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/337)) ([26a78cc](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/26a78cc07bcff19ef2d8b70bae7c2664697ea04a))
* **deps:** update anchore/sbom-action action to v0.15.9 ([#367](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/367)) ([76d0618](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/76d0618225757dec11df25bedc00e8003a0c0032))
* **deps:** update azure/setup-helm action to v4 ([#362](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/362)) ([539cba1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/539cba186c904e7d87f545b7b3cda5ec86343ec6))
* **deps:** update azure/setup-helm digest to b7246b1 ([#371](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/371)) ([7e3d63f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7e3d63ff31eb44c5f6e57fccd945556a27467172))
* **deps:** update docker/build-push-action digest to af5a7ed ([#372](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/372)) ([958dc55](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/958dc55ee53128c3729c6f3b1c3be218b20ee1fe))
* **deps:** update docker/setup-buildx-action digest to 0d103c3 ([#358](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/358)) ([d25999a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d25999a53c4157bd79ea54ecf133dac54f806afc))
* **deps:** update golang docker tag to v1.22 ([#338](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/338)) ([2913abb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2913abbf7a21f7cc42c07bed271ae79ec46fa873))
* **deps:** update google-github-actions/release-please-action digest to a37ac6e ([#375](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/375)) ([e88a92a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e88a92aabf49d48fd5d4461546bf023595dc64a3))
* **deps:** update helm/kind-action action to v1.9.0 ([#341](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/341)) ([17e4285](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/17e4285ee83ce7f66f72325bbd1838b2009a6005))
* **deps:** update softprops/action-gh-release action to v2 ([#373](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/373)) ([b080cf1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b080cf1953c8a969bf5789794a6ed7febff1c33b))

## [0.1.0](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.28...v0.1.0) (2024-02-01)


### ⚠ BREAKING CHANGES

* monitoring multiple clusters ([#266](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/266))

### Features

* monitoring multiple clusters ([#266](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/266)) ([95a67a0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/95a67a0db1db9aee6a18a638b861932e05926de6))


### Bug Fixes

* **deps:** update kubernetes packages to v0.29.1 ([#325](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/325)) ([26f7c71](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/26f7c714d97fddbfead9495baa8d62ccc5c33884))
* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/protocolbuffers/go to v1.32.0-20231116211251-9f5041346631.1 ([#331](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/331)) ([5247a1b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5247a1ba6ad89cb9cce9e7a05b0b6d3e0b0d4c6a))
* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/protocolbuffers/go to v1.32.0-20240128172516-6bf6a55ff115.1 ([#334](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/334)) ([162c9a6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/162c9a6091c41dd6ee9488acaf853970388aa73b))
* **deps:** update module github.com/onsi/gomega to v1.31.1 ([#324](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/324)) ([6e5854b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6e5854bcad6fe0a0aec2dbf237f4ff771e010422))
* **deps:** update module google.golang.org/grpc to v1.61.0 ([#330](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/330)) ([0e1cb4c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0e1cb4c68aea12ad57f9f8dc3f3e924341608a2f))


### Other

* **deps:** update actions/upload-artifact digest to 26f96df ([#329](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/329)) ([5e937ba](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5e937baedabd1a2f046f3066580f9a18f12f1f30))
* **deps:** update actions/upload-artifact digest to 694cdab ([#326](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/326)) ([0a32492](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0a32492cc1b3b7d7211169f40652b09feab5ff84))
* **deps:** update anchore/sbom-action action to v0.15.5 ([#327](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/327)) ([0bb5d76](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0bb5d7615e833519f539d3cad39d643e3ff71c38))
* **deps:** update anchore/sbom-action action to v0.15.8 ([#335](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/335)) ([c9efaa0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c9efaa016f233471d8a630431d9e13b04f96803a))

## [0.0.28](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.27...v0.0.28) (2024-01-14)


### Features

* Add license scan report and status ([#298](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/298)) ([f58daae](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f58daae0572eacba80241ec6cfa34998b7fe8ed6))
* add mattermost sink ([#303](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/303)) ([c6ff954](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c6ff954e2d3cfd50af8b142e86e5711823903f0e))
* add nodeSelector to Chart and k8sgpt-operator ([#292](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/292)) ([c008d22](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c008d221bc03c847c18acdbda0a3c585626bd4cf))


### Bug Fixes

* **deps:** update k8s.io/utils digest to e7106e6 ([#304](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/304)) ([a1edb2e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a1edb2eca5af04a08072f4285336b637e6387cc3))
* **deps:** update kubernetes packages to v0.29.0 ([#294](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/294)) ([3ca395e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3ca395e6b126f2c37290ba024e30558559994a59))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.14.0 ([#318](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/318)) ([65d5856](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/65d5856d9165d5921100f15b829d25131e8747ff))
* **deps:** update module github.com/prometheus/client_golang to v1.18.0 ([#301](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/301)) ([e088e15](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e088e152597f9e927f101319030026d547bab5c5))
* **deps:** update module google.golang.org/grpc to v1.60.1 ([#293](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/293)) ([8d5e5cd](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8d5e5cdbbfb0cb846f001059f4fedf3f59be7c62))


### Other

* **deps:** update actions/setup-python action to v5 ([#287](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/287)) ([a9bc7bf](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a9bc7bf55a14d65499249985d1ff5933e57cb217))
* **deps:** update actions/upload-artifact action to v4 ([#296](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/296)) ([5bedad6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5bedad6a6c91960871d2c929ca91ef1eea636c95))
* **deps:** update actions/upload-artifact digest to 1eb3cb2 ([#320](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/320)) ([88157df](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/88157df101ffec6715b74f3f39b1dbed42e36c54))
* **deps:** update anchore/sbom-action action to v0.15.2 ([#305](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/305)) ([efc169f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/efc169f68d7c7b5c52fc6501367bd9276e02df1c))
* **deps:** update anchore/sbom-action action to v0.15.3 ([#312](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/312)) ([4457381](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/44573815775186e805e1eb15cd8dec73adbee980))
* **deps:** update google-github-actions/release-please-action digest to cc61a07 ([#297](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/297)) ([5921187](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/592118770ec1b5b04e04f9375311a0f109aaa922))
* go version 121 ([#321](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/321)) ([85d3681](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/85d368114896eb6908f50efd9a190a31a08aa8b9))


### Docs

* local mode ([#319](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/319)) ([e0b56ef](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e0b56ef4ad66a2a011cb08acddb996db0dad5c6b))

## [0.0.27](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.26...v0.0.27) (2023-12-14)


### Features

* added llm metric analysis count ([#290](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/290)) ([abb97ab](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/abb97abc4c5785f8d5dbc020fdd390f5e0312ebd))


### Other

* **deps:** update actions/setup-go action to v5 ([#288](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/288)) ([2b15843](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2b158432859b734ffa09d524fb7e2dfb4e2780f0))
* **deps:** update anchore/sbom-action action to v0.15.1 ([#271](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/271)) ([0a41887](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0a4188744302e54cb4f2335b3e179bc582f72210))
* **deps:** update google-github-actions/release-please-action action to v4 ([#283](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/283)) ([fa91448](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/fa91448a2dcdd0f6002d3b850fbc227752eb7edd))
* **deps:** update google-github-actions/release-please-action digest to a2d8d68 ([#289](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/289)) ([87b8767](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/87b8767a6967f843adb4cdc9d33cc2c47242c495))
* this fix will only increment metrics if there are actually results which implies the backend was called ([#295](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/295)) ([f496f3e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f496f3e03c2981334ea19880627e0191d158f2db))

## [0.0.26](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.25...v0.0.26) (2023-12-02)


### Bug Fixes

* **deps:** update k8s.io/utils digest to b307cd5 ([#273](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/273)) ([9f89969](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9f8996931c6bea13b9a7c1b6e4ddc0d87791ebd4))


### Other

* update kube marker ([#281](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/281)) ([4617b30](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4617b30fadc4939ce8c02929c0a9c64b30d98ee2))

## [0.0.25](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.24...v0.0.25) (2023-12-01)


### Features

* rework cache & add gcs cache option ([#262](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/262)) ([c9f1290](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c9f1290bde9a25ea2ed7a16e6cc1d1c35b64d928))


### Bug Fixes

* **deps:** update module github.com/onsi/ginkgo/v2 to v2.13.2 ([#275](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/275)) ([ed3a031](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ed3a0315b1da79fc7ec7ea466bc1309f54c44592))


### Other

* **deps:** update docker/build-push-action digest to 4a13e50 ([#267](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/267)) ([7fedf7c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7fedf7c967532a415d7631ed7b7399c5dc6dde5a))
* fix missing integration ([#278](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/278)) ([e8cc010](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e8cc01042ed669c67ed9f2768fa10a7d4ba99dd6))

## [0.0.24](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.23...v0.0.24) (2023-11-16)


### Features

* results are labeled ([#264](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/264)) ([d3f7b9d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d3f7b9da359ae729d901be8c47b87e7eb9f315e7))


### Bug Fixes

* **deps:** update kubernetes packages to v0.28.4 ([#241](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/241)) ([9898aa3](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9898aa3c4e6e3f22e3af23b61e0e3b45145c070a))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.13.1 ([#260](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/260)) ([5f27b87](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5f27b87da2e564aa283c6bf3bacbe10ac885e723))
* **deps:** update module google.golang.org/grpc to v1.59.0 ([#257](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/257)) ([01fb7a3](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/01fb7a302bcb29b724cc1ad1091e68629f1ff0cb))


### Other

* **deps:** update gcr.io/kubebuilder/kube-rbac-proxy docker tag to v0.15.0 ([#239](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/239)) ([37f2da6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/37f2da633598b8e8e26838e62c59f1ca69dd34ef))
* **deps:** update google-github-actions/release-please-action digest to db8f2c6 ([#255](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/255)) ([2224748](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2224748dcd7fe1389f4193e8a15c2c80f46896ce))
* **deps:** update helm/chart-testing-action action to v2.6.1 ([#254](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/254)) ([c082313](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c08231397cda0bc05c6b8baec68fdbc22e05b8b6))

## [0.0.23](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.22...v0.0.23) (2023-11-12)


### Features

* add azure remote cache ([#246](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/246)) ([610e5de](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/610e5de3f9cd564f3ccfce6b7bf0b2b3efda630a))


### Bug Fixes

* **deps:** update module github.com/onsi/gomega to v1.29.0 ([#247](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/247)) ([067dd45](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/067dd45f39bbd8dade7438b5b7084a0f3b6d9035))
* **deps:** update module github.com/onsi/gomega to v1.30.0 ([#256](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/256)) ([91ef326](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/91ef326e426e63ccb6e4af2cbec1390b68cc5fc9))
* operator's cluster role permissions to match k8sgpt ([#258](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/258)) ([513bf82](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/513bf8248d479c2b3edeef1d2366e45d4aaf626b))


### Other

* **deps:** bump google.golang.org/grpc from 1.58.2 to 1.58.3 ([#250](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/250)) ([0787c8c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0787c8cd45f3b6ebac5b048eba819cbc3284ddd9))
* **deps:** update actions/checkout digest to b4ffde6 ([#242](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/242)) ([8e9bf51](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8e9bf51e0d84cb00b8edd37122b6f3756cdb6aed))
* **deps:** update actions/setup-python digest to 65d7f2d ([#243](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/243)) ([9500137](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/95001375d8ea2a215a73f174eff8e5fcff1f7a5e))
* **deps:** update google-github-actions/release-please-action digest to 4c5670f ([#244](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/244)) ([ec7a54c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ec7a54c354d4d6bd34836bf50c49ffab827bc963))
* **deps:** update helm/chart-testing-action action to v2.6.0 ([#253](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/253)) ([980705a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/980705a23d4942ba127b7b5d3a12888379ffd40c))

## [0.0.22](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.21...v0.0.22) (2023-10-15)


### Features

* add K8sGPT Custom Resource name as a prefix to slack messages ([#221](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/221)) ([5b5fd2f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5b5fd2f4be06f87d466517eec99d40b58bb64877))
* initial integration support ([#225](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/225)) ([246077e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/246077ec23b0bfbec7719ae9e6cbeca2ab29d1b4))


### Bug Fixes

* **deps:** update kubernetes packages to v0.28.2 ([#218](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/218)) ([63085af](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/63085af0359c21b2efa9749d461cb6dd6140b5d8))
* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/grpc/go to v1.3.0-20231002095256-194bc640518b.1 ([#222](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/222)) ([ac6a723](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ac6a723c74825e0b31c0b928000ba0c74743cde3))
* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/protocolbuffers/go to v1.31.0-20230919114723-34e017906403.1 ([#223](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/223)) ([c076067](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c07606706f97b1bf4543164334f74ee25304f868))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.12.1 ([#224](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/224)) ([fb0476d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/fb0476d5f200007c5f0f42b384ab1156d45c944e))
* **deps:** update module github.com/onsi/gomega to v1.28.0 ([#231](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/231)) ([bcacac3](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/bcacac3347dee0639d584e16b1d3328c76760665))
* **deps:** update module github.com/prometheus/client_golang to v1.17.0 ([#229](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/229)) ([2790e19](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2790e197709f9ba6c51e442e6adf1b12872197eb))
* **deps:** update module google.golang.org/grpc to v1.58.0 ([#209](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/209)) ([c3014c2](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c3014c215f0f748fd822311fb0409939b5312533))
* **deps:** update module google.golang.org/grpc to v1.58.1 ([#219](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/219)) ([f302b0c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/f302b0c918341fe7ed9cb5beac6c320d5be4ad2c))
* **deps:** update module google.golang.org/grpc to v1.58.2 ([#227](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/227)) ([c8e1163](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c8e116358f5295f98ae49f4a94dd132874e8ec51))
* update helm install command ([#235](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/235)) ([8373b8a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8373b8a192c06b2eba5936c02132b0160a1ba2bc))


### Other

* **deps:** update actions/checkout action to v4 ([#204](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/204)) ([98fefad](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/98fefaddfde1ac9ba9aff112ca91111b8db8c825))
* **deps:** update actions/checkout digest to 8ade135 ([#228](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/228)) ([9264875](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9264875d0d32036b0bf8dd0baac3b11f6affb0b9))
* **deps:** update actions/upload-artifact digest to a8a3f3a ([#208](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/208)) ([55614a8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/55614a8a5e995f0b592d3d2ed93b235db4a4dbe1))
* **deps:** update docker/build-push-action action to v5 ([#215](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/215)) ([a1f9d68](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a1f9d685230349545f4d87d9c8e4fc05b5dcd994))
* **deps:** update docker/build-push-action digest to 0a97817 ([#210](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/210)) ([3df6569](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3df6569f6ec8233e8842fd652b96ca2dbed2c573))
* **deps:** update docker/login-action action to v3 ([#216](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/216)) ([53ed0a9](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/53ed0a95c5d9d4d277fdbb56a99caeba5a5c1547))
* **deps:** update docker/setup-buildx-action action to v3 ([#217](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/217)) ([646c6f8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/646c6f822e57c69b5dd05a9232c9537d69a62934))
* only log and stop propagating backstage errors ([#232](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/232)) ([7fe8884](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7fe88841ac8e74298cdcc58f3e98763b459d6c23))

## [0.0.21](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.20...v0.0.21) (2023-08-28)


### Features

* remote config rework ([#201](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/201)) ([44e7c6b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/44e7c6b3e55f086fcf4c5971e75cf81afbbe518f))


### Bug Fixes

* **deps:** update kubernetes packages ([#196](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/196)) ([8cdbb96](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8cdbb96b4985c9766dae5c12888e3bc2e2a4c8d7))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.12.0 ([#197](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/197)) ([dd78856](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/dd7885605a025683becf528a37ce88434228a9a4))


### Other

* **deps:** update actions/checkout digest to f43a0e5 ([#198](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/198)) ([d06091c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d06091c0ec063731c099c5f9b03f363047f7c57a))
* **deps:** update actions/setup-go digest to 93397be ([#194](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/194)) ([d01b5a9](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d01b5a965aad6b53b21fda6fb445e1a874deffd5))
* **deps:** update docker/setup-buildx-action digest to 885d146 ([#200](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/200)) ([def4871](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/def48718b34eb140759cd7cf0face7cbd1154a45))
* updated schema for integrations support ([#202](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/202)) ([53af89d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/53af89d125afc6b121241658ddc892abd5c0dcfd))

## [0.0.20](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.19...v0.0.20) (2023-08-01)


### Features

* **operator:** add namespace to grafanaDashboard ([#168](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/168)) ([9c31c92](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9c31c9279549f1569b6c6b11326742799bf271ae))


### Bug Fixes

* compare the number of errors to update Results ([#167](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/167)) ([e805d2c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e805d2c5e29dd4db96e43bce5b5c3b2cc9c561aa))
* **deps:** update k8s.io/utils digest to 3b25d92 ([#191](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/191)) ([df6407c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/df6407c922b4057887f2866196d4ad1f0c785931))
* **deps:** update kubernetes packages to v0.27.4 ([#183](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/183)) ([afe44a6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/afe44a67f662f588ea13092fe8255309504f0fdf))
* **deps:** update module github.com/onsi/gomega to v1.27.10 ([#188](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/188)) ([1b4a6a2](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1b4a6a2f96e6aca9247c3d2ecf11b373e54c2103))
* **deps:** update module github.com/onsi/gomega to v1.27.9 ([#187](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/187)) ([a212521](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a2125217d25a9f2a48efd06ecb22fd85267f1fb9))
* **deps:** update module github.com/stretchr/testify to v1.8.4 ([#192](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/192)) ([2085708](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/20857089e6232eb4211bd23e282b5ed44a8670d5))
* **deps:** update module google.golang.org/grpc to v1.56.1 ([#165](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/165)) ([79366ab](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/79366abb339a091ee062a6e278da45463251dfef))
* **deps:** update module google.golang.org/grpc to v1.56.2 ([#177](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/177)) ([7290e54](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7290e5492805d640b8a5ab1bca4aa124f2840385))
* **deps:** update module google.golang.org/grpc to v1.57.0 ([#190](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/190)) ([d356f14](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d356f14c1d1da98adbe186903f2404bf1240cfe1))
* resources should be synced after k8sgptConfig CR update ([#174](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/174)) ([080a2b1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/080a2b132f1e36c1b7f457c42622e10faf229587))


### Other

* **deps:** update actions/setup-python digest to 61a6322 ([#182](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/182)) ([8888c73](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8888c7393f993c799fe65edfd748af05166d9fd9))
* **deps:** update anchore/sbom-action action to v0.14.3 ([#164](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/164)) ([12b2c36](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/12b2c36fc47e5d31cb64f88723ba0a47963cb0b6))
* **deps:** update docker/setup-buildx-action digest to 4c0219f ([#175](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/175)) ([6a0e96d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6a0e96d41e71816e6ff2e9f350bf635a15cef722))
* **deps:** update google-github-actions/release-please-action digest to 8016a66 ([#170](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/170)) ([6b383e6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6b383e65858b7d767a883f954ad7d0025b85f214))
* **deps:** update google-github-actions/release-please-action digest to ca6063f ([#184](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/184)) ([3d0e50c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3d0e50cb08da541207a0122cfb625aef0154bf41))
* **deps:** update helm/kind-action action to v1.8.0 ([#178](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/178)) ([3ca7fe3](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3ca7fe37fd6acb2e4c54e24a4a184edac17c9ce8))
* operator debug ([5a931fb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5a931fb293ecc5d0a9d92646bcab8d7a0299a324))

## [0.0.19](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.18...v0.0.19) (2023-06-20)


### Features

* refactored plus fixed client ([#162](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/162)) ([3f6355d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3f6355d526214d05b629d3aaa317e498be69418e))

## [0.0.18](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.17...v0.0.18) (2023-06-19)


### Features

* generic webhook ([#149](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/149)) ([4880645](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4880645086c890c3e2e93d3cf0728977632dfb92))
* refactor the ai spec ([#159](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/159)) ([6e1c394](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6e1c394ad0609f137064d74561fc5ca49325aebb))


### Bug Fixes

* broken link in readme ([#143](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/143)) ([47aa16e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/47aa16e4de4734c2ca689ba180ab2aef80e8dc7c))
* **deps:** update kubernetes packages to v0.27.3 ([#152](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/152)) ([b4b78ff](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b4b78ffe8996f55682cea8dd85c68969f9dac69e))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.10.0 ([#146](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/146)) ([12e0811](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/12e0811ed32cedc70aa2ab699136c27d1ef3a45b))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.11.0 ([#158](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/158)) ([cc61738](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/cc6173885f2f17f415899a65dd58d8ef284cf421))
* **deps:** update module github.com/onsi/gomega to v1.27.8 ([#145](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/145)) ([7141cc1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7141cc169e18e6004137f4d17ef6dbfaf3413916))
* **deps:** update module github.com/prometheus/client_golang to v1.16.0 ([#154](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/154)) ([ff3b3f6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/ff3b3f6caf54267d501f460ead8973606f14670e))
* **deps:** update module google.golang.org/grpc to v1.56.0 ([#157](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/157)) ([0d1b43c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0d1b43c3ba7c1dd18cec453010f3945174f57590))


### Other

* add crds to helm and update README file. ([#156](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/156)) ([705c61c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/705c61cf16d8c26240e0b894a818b0f30800a579))
* **deps:** update actions/checkout digest to c85c95e ([#151](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/151)) ([3c9a106](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3c9a106703041cb10ebe12c56c751762788bd5d5))
* **deps:** update docker/build-push-action digest to 2eb1c19 ([#150](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/150)) ([8a96e7a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8a96e7a9623cb208bdc1e1c5a7392413a97e9bb2))
* **deps:** update docker/login-action digest to 465a078 ([#147](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/147)) ([fc26d23](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/fc26d23757b55e6210cf664be30bc722acc58669))
* **deps:** update docker/setup-buildx-action digest to ecf9528 ([#148](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/148)) ([83fc2b6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/83fc2b60f8d44a1f6e5401256ae0136640711023))

## [0.0.17](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.16...v0.0.17) (2023-06-05)


### Features

* add backstage support ([#127](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/127)) ([1b267a6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1b267a68e49a4e549ce9881ecca90672133aca1c))
* add controller reference to resources ([#120](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/120)) ([293c07f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/293c07f4fdd9953284e8e41bea0b541a347b2dd5))
* add namespace selector for ServiceMonitor ([#135](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/135)) ([075caf5](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/075caf5e0999d4ef92027656f3d26ab8bdbfcdef))
* support arbitrary uid for openshift environments ([#126](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/126)) ([10484eb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/10484eb3d3768bec2222341e77b65f9338d7cb5a))


### Bug Fixes

* check first extraOptions reference ([#139](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/139)) ([d48562d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d48562dc13c4f2f7e6788ae17d55861456c2b240))
* connection issues ([#140](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/140)) ([0e2eb8c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0e2eb8c72485d24a7770fab3566eb963ef42c4f4))
* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/protocolbuffers/go to v1.30.0-20230524215339-41d88e13ab7e.1 ([#103](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/103)) ([283da2f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/283da2fab9b5815f89a445b4575fbc56d49297b4))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.9.7 ([#134](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/134)) ([2563b39](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2563b397379bb5ad3b53e884d5b8ed7e70535c72))


### Other

* add filters to operator helm chart's crd ([#130](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/130)) ([c1a235b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c1a235bd65cca4559d983a32e295640e887769f6))
* **deps:** update actions/setup-python digest to bd6b4b6 ([#121](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/121)) ([51deb68](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/51deb68eab84762efb7daf33f7c3fca2685c97f9))
* **deps:** update google-github-actions/release-please-action digest to 51ee8ae ([#124](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/124)) ([dde7a4c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/dde7a4c21648c97e6cb86552f1d5b999c82b42c8))

## [0.0.16](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.15...v0.0.16) (2023-05-24)


### Features

* add additional printer columns to Result CR ([#114](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/114)) ([778357d](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/778357d065079a342e4da4f85e07e07b5208456a))
* update deployment on version change in CR ([#119](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/119)) ([1bb8977](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1bb8977b1c6ad3d269d843621dbce859d4c43c19))


### Bug Fixes

* **deps:** update module sigs.k8s.io/controller-runtime to v0.15.0 ([#116](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/116)) ([49fab66](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/49fab663cafee3838a934aab46dccdc071938b93))

## [0.0.15](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.14...v0.0.15) (2023-05-22)


### Features

* add filters parameter to client API ([#96](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/96)) ([6c41ac5](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6c41ac5f49bf32a62efbe68d44a719a6e72bc28b))
* add grafana dashboard in helm chart ([#102](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/102)) ([b98b2d2](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b98b2d20dd64daf038daf2250877c86f3a1ae1d4))
* parameterise grafana's annotations and labels ([#111](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/111)) ([6d8056e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6d8056e12b1fe63a9361ec0dc4959a024f9ea243))


### Bug Fixes

* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/grpc/go to v1.3.0-20230515081240-6b5b845c638e.1 ([#77](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/77)) ([62aa2cb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/62aa2cbf3f4b8994c0d5b18b56538ab9ae27d5ce))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.9.5 ([#101](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/101)) ([40b8377](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/40b83777ad4eb49c3ebe50831ecefb789f52bca6))
* **deps:** update module github.com/onsi/gomega to v1.27.7 ([#110](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/110)) ([e8652be](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e8652be9fb2699fd386ac4a6cbc9a165056bf36e))


### Other

* **deps:** update actions/setup-go digest to fac708d ([#100](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/100)) ([42af949](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/42af9491e6ec076a800650cf0d32607ceee196b1))
* **deps:** update helm/kind-action action to v1.7.0 ([#104](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/104)) ([d1bc1ca](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d1bc1ca521ffce95979e15f4a749a669b3b85c62))
* readme ([#107](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/107)) ([c58f8b4](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c58f8b4d8661e64d4c08c8c22d96c50eb5c2bfc0))

## [0.0.14](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.13...v0.0.14) (2023-05-12)


### Bug Fixes

* Add missing backend from analysis request. ([#89](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/89)) ([a829a0a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a829a0a06ac5296cdbb1784b73b0eef31b9df80f))
* **deps:** update module buf.build/gen/go/k8sgpt-ai/k8sgpt/protocolbuffers/go to v1.28.1-20230510140658-54288a50e81c.4 ([#84](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/84)) ([3ed4269](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3ed42696a9991f71d97dd8634df09fcd8eefe54a))
* **deps:** update module google.golang.org/grpc to v1.55.0 ([#71](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/71)) ([009919f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/009919f574a9fb018324a668addd751a80234b32))
* readme namespaces ([#86](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/86)) ([7e04b61](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7e04b617deb3e4233872838d46b9f3a0e13d6471))


### Other

* updated the demo gif ([#87](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/87)) ([0843174](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0843174fbd582f4a47942748d94879f6e4d99953))

## [0.0.13](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.12...v0.0.13) (2023-05-11)


### Bug Fixes

* stagnent results ([#82](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/82)) ([1d58a0e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1d58a0e36ed293f884c68bd775cee17420f70084))


### Other

* updated readme url ([#78](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/78)) ([57bcb46](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/57bcb46e38e0c0959cbdd6e61c7b284e24652e1d))

## [0.0.12](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.11...v0.0.12) (2023-05-10)


### Features

* add grafana plugin and dashboards ([#65](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/65)) ([c3059bc](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c3059bc6fc9e9a08c40a5094f9b577b1a3feaf64))
* feat/direct pod ip ([#76](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/76)) ([5d82413](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5d82413954566601392e46acec90cad91349856e))

## [0.0.11](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.10...v0.0.11) (2023-05-09)


### Features

* fix grpc client creation slightly ([#73](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/73)) ([98b39a9](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/98b39a9310a910df28f6204afb7027335661c318))

## [0.0.10](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.9...v0.0.10) (2023-05-09)


### Features

* add additionalLabels to serviceMonitor ([#51](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/51)) ([d8497fc](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d8497fc09706bc51fa0d75d62cde1ab5f1f326df))
* add azureopenai backend ([#62](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/62)) ([d51cc3e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d51cc3ead261387365d5e3333f358b8a8db8cb85))
* migrate api client to grpc ([#68](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/68)) ([809b877](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/809b8776504472904bd5a8146a6947e50b1b1311))
* register all the custom prom metrics ([#67](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/67)) ([e8a2074](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e8a20749e3b807e15fc4b7378df790ded031b7bf))


### Bug Fixes

* **deps:** update module github.com/onsi/ginkgo/v2 to v2.9.3 ([#56](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/56)) ([6657a40](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6657a404d7451d78896e2b0c9eb9be7267329d38))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.9.4 ([#58](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/58)) ([2f4ae37](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2f4ae37e1bdfd0913ee3a66db42c74885650b81e))
* **deps:** update module github.com/prometheus/client_golang to v1.15.1 ([#57](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/57)) ([5770f5f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5770f5f8ca609042aee15897dd182c0fe27d9bd7))
* fix readme example ([#70](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/70)) ([27ee7ff](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/27ee7ff90a0e8d0a6070f44a2cdb1575c0aba38a))


### Docs

* add LocalAI example to README ([#18](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/18)) ([aea19f4](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/aea19f49a6031a051db2eabbbbbc4e3609513d35))
* fix localai's backend name ([#64](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/64)) ([2f69d29](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2f69d29699b3e70ad8c10c9f4bc146446549d693))


### Other

* added changing banners ([#50](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/50)) ([fd25d49](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/fd25d49f00d0f7a5d7b537e0a20ee8e5ea9b7cb7))
* **deps:** update anchore/sbom-action action to v0.14.2 ([#66](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/66)) ([12ada7e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/12ada7e9e26ed061c898c59609f8abece22c2ee5))
* **deps:** update golang docker tag to v1.20.4 ([#54](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/54)) ([b6d6046](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b6d60466d9ad50656267f236f783d8aab72dea0f))
* update helm readme with servicemonitor labels ([#55](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/55)) ([d0a71fb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d0a71fb276b953d29164c2c47578788b13ab79df))
* update readme ([#59](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/59)) ([59583eb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/59583eb761f3ce220fd36073ac69c9437d4cac57))
* updated logo ([d6b6f42](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d6b6f4212046c32b66a27703b4a45f76e2e1a377))

## [0.0.9](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.8...v0.0.9) (2023-04-28)


### Features

* update artifacthub annotations ([5a5ae40](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5a5ae40efe5ed75ee22ba72c1fb22105855e5e14))


### Bug Fixes

* **deps:** update module github.com/onsi/gomega to v1.27.6 ([#28](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/28)) ([1b781d0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1b781d09ce18107d8d4e046f30997bfce32799a9))
* **deps:** update module github.com/prometheus/client_golang to v1.15.0 ([#40](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/40)) ([97b644f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/97b644f11cb5606ddab64bc96dc2d0a39162e8dd))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.14.6 ([#35](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/35)) ([c135030](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c135030f695c753107789239d79b324ee04173d9))
* disable version checking for helm charts ([#37](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/37)) ([d6929b3](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d6929b3212f719ebf97218e506b1175525719b95))
* ignore old client go packages in renovate ([#43](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/43)) ([4a84b0e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/4a84b0e2822db6786e60ec2b602712d2806d47d6))


### Other

* **deps:** pin dependencies ([#27](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/27)) ([6e9f78c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6e9f78c03264bc103bb06d296b0eaa94f9233c23))
* **deps:** update actions/checkout action to v3 ([#41](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/41)) ([1df8133](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1df81336cb6fb1cffc9e308038faf98b8bd7c7cd))
* **deps:** update gcr.io/kubebuilder/kube-rbac-proxy docker tag to v0.14.1 ([#36](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/36)) ([58a0677](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/58a0677291cc1b62702ac76b8a9ba84230011ac1))
* **deps:** update helm/kind-action action to v1.5.0 ([#38](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/38)) ([b70aad5](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/b70aad5aa9731cd3c65d20392486f9f796557252))


### Docs

* add artifacthub badge and chart readme ([#45](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/45)) ([99c55f2](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/99c55f2afb28cb674e87148ff50c7c0b249e2051))

## [0.0.8](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.7...v0.0.8) (2023-04-28)


### Bug Fixes

* helm-release ([#32](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/32)) ([59047bf](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/59047bfb0fc83e39247f1e6ba4031e3b54d2494a))


### Other

* updated example readme ([#30](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/30)) ([2701072](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/2701072113b3b1bd6f1f85fbec00d4f0e8bae628))

## [0.0.7](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.6...v0.0.7) (2023-04-28)


### Features

* cutting new release ([#22](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/22)) ([5e8acc2](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5e8acc2f689ad8f4deea28d9bd7cb7c2a469430e))


### Bug Fixes

* bug with servicemonitor ([#24](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/24)) ([35c8b8c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/35c8b8ce1b3bb77eef8df4f7a4f5a555d21d47af))


### Other

* helm releasing and testing ([#26](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/26)) ([c337d33](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c337d330942a9cfdbea84b05cbf47729ca4e557b))

## [0.0.6](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.5...v0.0.6) (2023-04-28)


### Other

* added missing chart ([83ceb6c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/83ceb6c746b5ddb7cf18d41f3a40b7d5c057380a))

## [0.0.5](https://github.com/k8sgpt-ai/k8sgpt-operator/compare/v0.0.4...v0.0.5) (2023-04-27)


### Other

* fixing missing release trigger ([#15](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/15)) ([46ae78b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/46ae78bf146d088582c1d4718050a91928a43b56))

## 0.0.4 (2023-04-27)


### Features

* created chart ([a6fb0b9](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a6fb0b977f7f2339fd9b7d1f44367abb5c414ed3))
* first ([1186581](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1186581f3b0a4d876b51030169e9685e5832d1de))
* improved helm build process ([61400f1](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/61400f1f70d22ed0e19f3709c640899249f80703))
* removed branch protection from settings ([c1708fe](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c1708feabf8e777ee9f3e8355563fe5c8ddaba21))
* update ([3df4820](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3df4820f10730cc332ba2c20cd3c49ae92b830d6))
* update settings ([6752ff0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6752ff01ff43a9613b11197882ec78678f233c14))


### Bug Fixes

* added settings again ([3461178](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/346117818cb467e60cca0ea59a39c4aa2751d948))
* added settings again ([d42fd39](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d42fd391589b265bb7c994fe0d6f56eea385b98d))
* issues after changing version ([#13](https://github.com/k8sgpt-ai/k8sgpt-operator/issues/13)) ([5e4705f](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/5e4705f2b9d8087151c5e1a3f3325312a9eb6b98))
* settings ([1ec4e8e](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1ec4e8e03222db88d43c85fc07eac5562ebc22ff))
* settings.yml ([6d9eddb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6d9eddbdab6ce4738c8800a1223a1d4ed08d462c))


### Other

* adding metrics ([20e38ed](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/20e38ed6a529c9d1772cdf9253c4eb44ac823a34))
* adding metrics ([8e9a612](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/8e9a6127dc946e912f751279b6d8836e55fe8a0b))
* adding metrics ([e326fa0](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/e326fa09278284d1446d010c85d8c0182824283e))
* adding rp ([7f2c4ff](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/7f2c4ff73d9ab18c58a88a6cb2d8481f28354db7))
* helm update for new OCI url ([03567a3](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/03567a3273e6f5c3bd7c0ae8c599d5dfc9d52102))
* moved to fixed service name ([16df54c](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/16df54c079bec3b310784fc37f04bb13dc801c33))
* refactor image location ([1a60e62](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1a60e622aca40a1a3fae6fd4730b24f43ff3b911))
* release 0.0.1 ([057ba6b](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/057ba6b6c8c3ce6f5605ba55d3b7f6abd3c1b634))
* release 0.0.4 ([43fcdc3](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/43fcdc313003e067c3c1c4ff0936cbf5984e1bbf))
* repairing issues with helm ([3c889d6](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/3c889d6f1f91dc0f483d30459c34d172af0a2b29))
* repairing issues with helm ([1ad2b42](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/1ad2b42a38f471925dbc6da79cf63d3738e9c060))
* update format of Apache2 license ([a1bb757](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a1bb75740c5f06d777254741d65ecc21fdce03ef))
* updated and repaired ([9741bcc](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/9741bcc719db6e1fa87c924d3588c89224dfcbd2))
* updated and repaired ([293755a](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/293755ad7c5cf9948df68514778bd7b889a247e4))
* updated artwork ([94282f9](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/94282f9ae2993a550de4dd0cfb454760bc0b3ee4))
* updated default k8sgpt version in example ([c0b7574](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/c0b7574b6a197ee28266aed833ea7157fba63c6a))
* updated nocache ([d4bf6eb](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d4bf6eb5dd2861857e1ba1f5c2e56480c375289d))
* updated operator image ([a4a2b92](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/a4a2b928f1136fb0ea0c2a49288f8d2e98ebd730))
* updated readme ([d86aace](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/d86aace1fccfb4ff348f695f15045b6ea011be6b))
* updated readme ([6479647](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/6479647a4946942e28883883da409eb2c8e17cd6))
* updated readme ([01e07f4](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/01e07f4d8893a4740d4f76a9eb0b144c49dd9daa))
* updated readme ([0ca90a8](https://github.com/k8sgpt-ai/k8sgpt-operator/commit/0ca90a8dfded250c9cda3cedba00a5bb696baccc))
