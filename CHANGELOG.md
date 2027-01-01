# Changelog

## [1.0.0](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.49...v1.0.0) (2027-01-01)


### ⚠ BREAKING CHANGES

* garage_bucket.id is read-only, max_size, max_objects and expiration_days cannot be negative, website documents need website_access_enabled = true, and the provider scheme must be http or https.
* permissions set to false are now revoked, and destroying garage_bucket_key now removes the key's access to the bucket.
* destroying garage_bucket now deletes the bucket in Garage. Garage refuses to delete a bucket that still holds objects.
* destroying garage_key now deletes the key in Garage.

### Bug Fixes

* delete and rename access keys in Garage ([dc9dd8a](https://github.com/d0ugal/terraform-provider-garage/commit/dc9dd8a59a774688ec0732bbe46db1f300ad6e5d))
* delete buckets, rename aliases and apply expiration_days ([019a0f6](https://github.com/d0ugal/terraform-provider-garage/commit/019a0f6892545aa87f0d6564d01e496d5a7110c9))
* keep lifecycle rules and aliases that Terraform does not manage ([b277956](https://github.com/d0ugal/terraform-provider-garage/commit/b277956cd059eeb35a4cde30ad6b8104e6d38ed4))
* read the secret of an imported key ([3757151](https://github.com/d0ugal/terraform-provider-garage/commit/3757151cca0d3455674b1033f8bf4c597d53148c))
* reject configuration that was silently ignored ([b32d8f9](https://github.com/d0ugal/terraform-provider-garage/commit/b32d8f991428fec4b6c11a7c5ceea4d4e3192309))
* revoke bucket key permissions on downgrade and destroy ([2ff2d72](https://github.com/d0ugal/terraform-provider-garage/commit/2ff2d720fed289855213680328b72b6f0318c193))

## [0.2.49](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.48...v0.2.49) (2026-12-21)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 6871568 ([#359](https://github.com/d0ugal/terraform-provider-garage/issues/359)) ([66887c9](https://github.com/d0ugal/terraform-provider-garage/commit/66887c9fbb286b7ea01bcaf0b434011678c26b42))
* update module github.com/hashicorp/hcl/v2 to v2.26.0 ([#356](https://github.com/d0ugal/terraform-provider-garage/issues/356)) ([f4414fc](https://github.com/d0ugal/terraform-provider-garage/commit/f4414fcd70bf687b3ffab577bf9d7b41417fbf04))
* update module github.com/zclconf/go-cty to v1.20.1 ([#354](https://github.com/d0ugal/terraform-provider-garage/issues/354)) ([b745571](https://github.com/d0ugal/terraform-provider-garage/commit/b7455717e405c52820d062a3bda3cd0d77008b13))

## [0.2.48](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.47...v0.2.48) (2026-12-14)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 5f09e1c ([#352](https://github.com/d0ugal/terraform-provider-garage/issues/352)) ([b98b9c4](https://github.com/d0ugal/terraform-provider-garage/commit/b98b9c4050572f0ebff4886501875ef7c9c4d875))

## [0.2.47](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.46...v0.2.47) (2026-12-11)


### Bug Fixes

* update go toolchain directive to v1.27.5 ([#342](https://github.com/d0ugal/terraform-provider-garage/issues/342)) ([2cd554e](https://github.com/d0ugal/terraform-provider-garage/commit/2cd554e0f0c72c12300e0596858184d567b118ee))
* update google.golang.org/genproto/googleapis/rpc digest to ec42e8b ([#340](https://github.com/d0ugal/terraform-provider-garage/issues/340)) ([75ba8fb](https://github.com/d0ugal/terraform-provider-garage/commit/75ba8fb3d71491ef2179f716ba064348486bc820))
* update module golang.org/x/mod to v0.44.0 ([#345](https://github.com/d0ugal/terraform-provider-garage/issues/345)) ([6cc8740](https://github.com/d0ugal/terraform-provider-garage/commit/6cc874044334ec8a286f16672cb6bcf5f3e968ca))
* update module golang.org/x/net to v0.64.0 ([#343](https://github.com/d0ugal/terraform-provider-garage/issues/343)) ([7af7992](https://github.com/d0ugal/terraform-provider-garage/commit/7af7992f0ba23b2459c64f91bc453d4c04cbfef6))
* update module golang.org/x/net to v0.65.0 ([#346](https://github.com/d0ugal/terraform-provider-garage/issues/346)) ([37a32f8](https://github.com/d0ugal/terraform-provider-garage/commit/37a32f82026b3760fe7e44fd3b5e8c515c99f0b7))
* update module golang.org/x/tools to v0.54.0 ([#349](https://github.com/d0ugal/terraform-provider-garage/issues/349)) ([79fafa4](https://github.com/d0ugal/terraform-provider-garage/commit/79fafa4d09ec15ee3b9608ad70d4df63dfb8e71c))
* update module google.golang.org/grpc to v1.85.1 ([#344](https://github.com/d0ugal/terraform-provider-garage/issues/344)) ([d06d82d](https://github.com/d0ugal/terraform-provider-garage/commit/d06d82d5f272efb1f22c7a9d7cfbfa6af195806e))
* update module google.golang.org/grpc to v1.86.0 ([#350](https://github.com/d0ugal/terraform-provider-garage/issues/350)) ([3e4e4d9](https://github.com/d0ugal/terraform-provider-garage/commit/3e4e4d9524ea3024909ab284838d037697fc7b6e))

## [0.2.46](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.45...v0.2.46) (2026-12-02)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 22e8acf ([#337](https://github.com/d0ugal/terraform-provider-garage/issues/337)) ([351fd16](https://github.com/d0ugal/terraform-provider-garage/commit/351fd167304b0190ff73d07911e745ecac56e61b))
* update google.golang.org/genproto/googleapis/rpc digest to 28d205f ([#335](https://github.com/d0ugal/terraform-provider-garage/issues/335)) ([4d0abeb](https://github.com/d0ugal/terraform-provider-garage/commit/4d0abeb4084b0075c76f78c7b60958a077938d88))

## [0.2.45](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.44...v0.2.45) (2026-12-01)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 828f6ef ([#332](https://github.com/d0ugal/terraform-provider-garage/issues/332)) ([60cbc9f](https://github.com/d0ugal/terraform-provider-garage/commit/60cbc9fbea19125a545ce72794215db6d38a01f4))

## [0.2.44](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.43...v0.2.44) (2026-11-23)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 1e707ab ([#330](https://github.com/d0ugal/terraform-provider-garage/issues/330)) ([04f778d](https://github.com/d0ugal/terraform-provider-garage/commit/04f778d319a101df67bd046d31eec82927eaf954))

## [0.2.43](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.42...v0.2.43) (2026-11-19)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to c8830f6 ([#329](https://github.com/d0ugal/terraform-provider-garage/issues/329)) ([cc59622](https://github.com/d0ugal/terraform-provider-garage/commit/cc596227f7c37d2e659c532669381a41b8c34569))
* update module github.com/hashicorp/terraform-plugin-sdk/v2 to v2.41.1 ([#328](https://github.com/d0ugal/terraform-provider-garage/issues/328)) ([979e97a](https://github.com/d0ugal/terraform-provider-garage/commit/979e97a4830c6a72eff0ed916fba2cda581231e2))
* update module golang.org/x/net to v0.63.0 ([#325](https://github.com/d0ugal/terraform-provider-garage/issues/325)) ([435e325](https://github.com/d0ugal/terraform-provider-garage/commit/435e325712decf9db0e412063615dcfc5f2e56a5))
* update module golang.org/x/tools to v0.53.0 ([#326](https://github.com/d0ugal/terraform-provider-garage/issues/326)) ([a9308c2](https://github.com/d0ugal/terraform-provider-garage/commit/a9308c21da90fb4d64d4dfedaf350d78d09625ae))

## [0.2.42](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.41...v0.2.42) (2026-11-17)


### Bug Fixes

* update go toolchain directive to v1.27.4 ([#320](https://github.com/d0ugal/terraform-provider-garage/issues/320)) ([cb301aa](https://github.com/d0ugal/terraform-provider-garage/commit/cb301aad70ff894971393fd14f49accfe6fdab80))
* update google.golang.org/genproto/googleapis/rpc digest to fd2c768 ([#322](https://github.com/d0ugal/terraform-provider-garage/issues/322)) ([98ca395](https://github.com/d0ugal/terraform-provider-garage/commit/98ca3953d76be9cfa450012624e19983ed0c73e7))

## [0.2.41](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.40...v0.2.41) (2026-11-10)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 09e21b2 ([#317](https://github.com/d0ugal/terraform-provider-garage/issues/317)) ([0d58711](https://github.com/d0ugal/terraform-provider-garage/commit/0d58711377dd8bc211f4a9900d28487633e34618))
* update module github.com/zclconf/go-cty to v1.20.0 ([#313](https://github.com/d0ugal/terraform-provider-garage/issues/313)) ([937bd7e](https://github.com/d0ugal/terraform-provider-garage/commit/937bd7e377bfe54fbfdc5ffaccd1024796013e84))
* update module golang.org/x/mod to v0.43.0 ([#315](https://github.com/d0ugal/terraform-provider-garage/issues/315)) ([abe99c4](https://github.com/d0ugal/terraform-provider-garage/commit/abe99c4fe2c7e6bbc2d9b85f7db61d3633f1578f))
* update module golang.org/x/sync to v0.25.0 ([#316](https://github.com/d0ugal/terraform-provider-garage/issues/316)) ([5b70621](https://github.com/d0ugal/terraform-provider-garage/commit/5b70621cd00069f91f6fe4192a651f8fc7b9bb15))
* update module golang.org/x/sys to v0.50.0 ([#318](https://github.com/d0ugal/terraform-provider-garage/issues/318)) ([b53c3ae](https://github.com/d0ugal/terraform-provider-garage/commit/b53c3aef3d721820dbc50bcc565bebb04fd51315))
* update module golang.org/x/text to v0.44.0 ([#319](https://github.com/d0ugal/terraform-provider-garage/issues/319)) ([770e8f7](https://github.com/d0ugal/terraform-provider-garage/commit/770e8f7b32968a59902f27fdf08e16d6beb77ab6))

## [0.2.40](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.39...v0.2.40) (2026-11-05)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to d1e00e9 ([#310](https://github.com/d0ugal/terraform-provider-garage/issues/310)) ([1867aa6](https://github.com/d0ugal/terraform-provider-garage/commit/1867aa64e57517e310c09995ace859bea6a1f0bf))

## [0.2.39](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.38...v0.2.39) (2026-11-02)


### Bug Fixes

* update module github.com/hashicorp/terraform-registry-address to v0.5.1 ([#309](https://github.com/d0ugal/terraform-provider-garage/issues/309)) ([626a88b](https://github.com/d0ugal/terraform-provider-garage/commit/626a88b05ecf25055f708a67ee4aabde57de3d26))
* update module golang.org/x/net to v0.62.0 ([#308](https://github.com/d0ugal/terraform-provider-garage/issues/308)) ([195ad29](https://github.com/d0ugal/terraform-provider-garage/commit/195ad2908bdc90cafa96d8be0ee8de2390dd650d))
* update module google.golang.org/grpc to v1.85.0 ([#306](https://github.com/d0ugal/terraform-provider-garage/issues/306)) ([b2ac06a](https://github.com/d0ugal/terraform-provider-garage/commit/b2ac06a07be5420a81dedd6948d6c07a2537caf2))

## [0.2.38](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.37...v0.2.38) (2026-10-26)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 2ffab32 ([#304](https://github.com/d0ugal/terraform-provider-garage/issues/304)) ([031c724](https://github.com/d0ugal/terraform-provider-garage/commit/031c7243636296b8ab84b7c063aa5cc207492a15))

## [0.2.37](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.36...v0.2.37) (2026-10-21)


### Bug Fixes

* update go toolchain directive to v1.27.3 ([#301](https://github.com/d0ugal/terraform-provider-garage/issues/301)) ([78905c0](https://github.com/d0ugal/terraform-provider-garage/commit/78905c0ba840d93303b5be8bdebf080f30b90f8a))
* update google.golang.org/genproto/googleapis/rpc digest to ce908d2 ([#300](https://github.com/d0ugal/terraform-provider-garage/issues/300)) ([010e6ee](https://github.com/d0ugal/terraform-provider-garage/commit/010e6ee1803a73c15a898919d811a7d1075689d2))

## [0.2.36](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.35...v0.2.36) (2026-10-14)


### Bug Fixes

* update go toolchain directive to v1.27.2 ([#288](https://github.com/d0ugal/terraform-provider-garage/issues/288)) ([77a2ea9](https://github.com/d0ugal/terraform-provider-garage/commit/77a2ea9fcca61a4c721c36541ad39132cba6940a))
* update google.golang.org/genproto/googleapis/rpc digest to 4341edf ([#297](https://github.com/d0ugal/terraform-provider-garage/issues/297)) ([7240af6](https://github.com/d0ugal/terraform-provider-garage/commit/7240af681973d6bf55f2f46811f79ea17de315f4))
* update module github.com/mattn/go-colorable to v0.1.16 ([#286](https://github.com/d0ugal/terraform-provider-garage/issues/286)) ([b55703c](https://github.com/d0ugal/terraform-provider-garage/commit/b55703c1fd8a1cf7b1ebc5749992db21380d3df5))
* update module golang.org/x/mod to v0.42.0 ([#294](https://github.com/d0ugal/terraform-provider-garage/issues/294)) ([5dd33c9](https://github.com/d0ugal/terraform-provider-garage/commit/5dd33c9ab15fe3c723b96cd3ee78759e5aa61f94))
* update module golang.org/x/net to v0.60.0 ([#289](https://github.com/d0ugal/terraform-provider-garage/issues/289)) ([25311a1](https://github.com/d0ugal/terraform-provider-garage/commit/25311a18ff0108d2d1a70ba76e3aab178aa8b217))
* update module golang.org/x/net to v0.61.0 ([#295](https://github.com/d0ugal/terraform-provider-garage/issues/295)) ([d24ff9c](https://github.com/d0ugal/terraform-provider-garage/commit/d24ff9c0d9bb403e8418e481846f6e6b394e0c36))
* update module golang.org/x/sync to v0.24.0 ([#291](https://github.com/d0ugal/terraform-provider-garage/issues/291)) ([8a1f4b6](https://github.com/d0ugal/terraform-provider-garage/commit/8a1f4b6cf72876cb4ed5f7bc3096ea4683c90461))
* update module golang.org/x/sys to v0.49.0 ([#292](https://github.com/d0ugal/terraform-provider-garage/issues/292)) ([6e1ce4c](https://github.com/d0ugal/terraform-provider-garage/commit/6e1ce4c8ef3c801274c2bb76aae3a443e423bac6))
* update module golang.org/x/text to v0.43.0 ([#293](https://github.com/d0ugal/terraform-provider-garage/issues/293)) ([0cc8b07](https://github.com/d0ugal/terraform-provider-garage/commit/0cc8b07ef161e60bd22ff49b9c8522daa2426de6))
* update module golang.org/x/tools to v0.52.0 ([#296](https://github.com/d0ugal/terraform-provider-garage/issues/296)) ([2635b66](https://github.com/d0ugal/terraform-provider-garage/commit/2635b663f1389f805ec32123deebb2fa0d6a101b))

## [0.2.35](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.34...v0.2.35) (2026-10-05)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to fad4113 ([#285](https://github.com/d0ugal/terraform-provider-garage/issues/285)) ([d9dd1d9](https://github.com/d0ugal/terraform-provider-garage/commit/d9dd1d956bbb1dab067bbd8e60b978e9c0a0e318))
* update module golang.org/x/tools to v0.51.0 ([#284](https://github.com/d0ugal/terraform-provider-garage/issues/284)) ([18f91fd](https://github.com/d0ugal/terraform-provider-garage/commit/18f91fd6672fd7f06e99d596716825ff93c5fb7a))
* update module google.golang.org/grpc to v1.84.0 ([#275](https://github.com/d0ugal/terraform-provider-garage/issues/275)) ([b2b2d8b](https://github.com/d0ugal/terraform-provider-garage/commit/b2b2d8b44abf44131d841c3b713a33590bc07c4b))

## [0.2.34](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.33...v0.2.34) (2026-09-29)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 8a89bd6 ([#280](https://github.com/d0ugal/terraform-provider-garage/issues/280)) ([da05925](https://github.com/d0ugal/terraform-provider-garage/commit/da059254f07102c026cff2ab1450ca77b515de0b))

## [0.2.33](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.32...v0.2.33) (2026-09-21)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to b142276 ([#278](https://github.com/d0ugal/terraform-provider-garage/issues/278)) ([918c9b5](https://github.com/d0ugal/terraform-provider-garage/commit/918c9b5109a9e61af33d7c6d2c4f8b1f478fcc58))
* update google.golang.org/genproto/googleapis/rpc digest to cecb647 ([#277](https://github.com/d0ugal/terraform-provider-garage/issues/277)) ([63e1f92](https://github.com/d0ugal/terraform-provider-garage/commit/63e1f921cf3f38ff6fbe673813b7ad4776d07af4))
* update google.golang.org/genproto/googleapis/rpc digest to eeb232e ([#276](https://github.com/d0ugal/terraform-provider-garage/issues/276)) ([d7de1b2](https://github.com/d0ugal/terraform-provider-garage/commit/d7de1b24faa51ca74ce08856a74447df8c894a5b))
* update module github.com/hashicorp/go-uuid to v1.0.4 ([#279](https://github.com/d0ugal/terraform-provider-garage/issues/279)) ([765ceb0](https://github.com/d0ugal/terraform-provider-garage/commit/765ceb0a692fcbe2a814cda2077f8281015547da))
* update module github.com/hashicorp/hcl/v2 to v2.25.0 ([#272](https://github.com/d0ugal/terraform-provider-garage/issues/272)) ([399b6c4](https://github.com/d0ugal/terraform-provider-garage/commit/399b6c4ce11610d02a4b0c9807d8def08c64e795))

## [0.2.32](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.31...v0.2.32) (2026-09-12)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to f61a6ca ([#270](https://github.com/d0ugal/terraform-provider-garage/issues/270)) ([ae55f1e](https://github.com/d0ugal/terraform-provider-garage/commit/ae55f1eda5ff05e8f8fa1b6b9db0bbe0ddc18eb2))
* update module golang.org/x/mod to v0.41.0 ([#263](https://github.com/d0ugal/terraform-provider-garage/issues/263)) ([4925d1b](https://github.com/d0ugal/terraform-provider-garage/commit/4925d1b9e04612f46177923e122c0afd05a06a32))
* update module golang.org/x/net to v0.59.0 ([#268](https://github.com/d0ugal/terraform-provider-garage/issues/268)) ([7596151](https://github.com/d0ugal/terraform-provider-garage/commit/7596151cc0b76b832d2e0763cdc4f826c6bb0c29))
* update module golang.org/x/sync to v0.23.0 ([#264](https://github.com/d0ugal/terraform-provider-garage/issues/264)) ([277b729](https://github.com/d0ugal/terraform-provider-garage/commit/277b72936d720d75a201416ca27adde7dd8b1210))
* update module golang.org/x/sys to v0.48.0 ([#266](https://github.com/d0ugal/terraform-provider-garage/issues/266)) ([0240a34](https://github.com/d0ugal/terraform-provider-garage/commit/0240a34d108fac5e3ce42e6e4ae5b2b391329535))
* update module golang.org/x/text to v0.42.0 ([#267](https://github.com/d0ugal/terraform-provider-garage/issues/267)) ([ea06fef](https://github.com/d0ugal/terraform-provider-garage/commit/ea06fefb8e7bb6673d87a374b29788038230d753))
* update module golang.org/x/tools to v0.50.0 ([#269](https://github.com/d0ugal/terraform-provider-garage/issues/269)) ([baea76b](https://github.com/d0ugal/terraform-provider-garage/commit/baea76b4911ed515bc4cb64e750aecd090795d33))

## [0.2.31](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.30...v0.2.31) (2026-09-08)


### Bug Fixes

* update go toolchain directive to v1.26.6 ([#246](https://github.com/d0ugal/terraform-provider-garage/issues/246)) ([966ff00](https://github.com/d0ugal/terraform-provider-garage/commit/966ff00ecff70a439c3a66cc4d57a29b20a296a1))
* update go toolchain directive to v1.26.7 ([#252](https://github.com/d0ugal/terraform-provider-garage/issues/252)) ([9bf3c72](https://github.com/d0ugal/terraform-provider-garage/commit/9bf3c722cae81f65d10dcc16813740179def6612))
* update go toolchain directive to v1.27.0 ([#254](https://github.com/d0ugal/terraform-provider-garage/issues/254)) ([e07ffb9](https://github.com/d0ugal/terraform-provider-garage/commit/e07ffb9a1aa11e917006e0d22090ade44c50aa1d))
* update go toolchain directive to v1.27.1 ([#259](https://github.com/d0ugal/terraform-provider-garage/issues/259)) ([9698b03](https://github.com/d0ugal/terraform-provider-garage/commit/9698b037dba8af5eb135164170d254aafa0756cd))
* update google.golang.org/genproto/googleapis/rpc digest to 08b0e42 ([#253](https://github.com/d0ugal/terraform-provider-garage/issues/253)) ([eeecb28](https://github.com/d0ugal/terraform-provider-garage/commit/eeecb2892f8e476915469802d3c2e71420ede068))
* update google.golang.org/genproto/googleapis/rpc digest to 18b4a75 ([#258](https://github.com/d0ugal/terraform-provider-garage/issues/258)) ([cc45911](https://github.com/d0ugal/terraform-provider-garage/commit/cc45911531bc30177724093b786e6edeb8cfc826))
* update google.golang.org/genproto/googleapis/rpc digest to 1b09341 ([#250](https://github.com/d0ugal/terraform-provider-garage/issues/250)) ([a1a35f4](https://github.com/d0ugal/terraform-provider-garage/commit/a1a35f464320cf8dda486e4caba986d855126e93))
* update google.golang.org/genproto/googleapis/rpc digest to ac3dfec ([#249](https://github.com/d0ugal/terraform-provider-garage/issues/249)) ([b2a2744](https://github.com/d0ugal/terraform-provider-garage/commit/b2a27446b360d3e6469b525c0a8ebab935ad6092))
* update google.golang.org/genproto/googleapis/rpc digest to b1c236e ([#260](https://github.com/d0ugal/terraform-provider-garage/issues/260)) ([fd87038](https://github.com/d0ugal/terraform-provider-garage/commit/fd8703858d98034bee54b0d68051b4506088a93d))
* update google.golang.org/genproto/googleapis/rpc digest to d0f1323 ([#261](https://github.com/d0ugal/terraform-provider-garage/issues/261)) ([ee15777](https://github.com/d0ugal/terraform-provider-garage/commit/ee157771c7477c8903fd6d91132fa83f93f1338d))
* update google.golang.org/genproto/googleapis/rpc digest to da73d73 ([#257](https://github.com/d0ugal/terraform-provider-garage/issues/257)) ([7f83abb](https://github.com/d0ugal/terraform-provider-garage/commit/7f83abb907a21b2de1decfae3bd9d498677a1dac))
* update google.golang.org/genproto/googleapis/rpc digest to f8649dd ([#262](https://github.com/d0ugal/terraform-provider-garage/issues/262)) ([c2acf2e](https://github.com/d0ugal/terraform-provider-garage/commit/c2acf2ebab8a22830507a10bc67001503f776749))
* update module golang.org/x/mod to v0.40.0 ([#247](https://github.com/d0ugal/terraform-provider-garage/issues/247)) ([861dcd8](https://github.com/d0ugal/terraform-provider-garage/commit/861dcd88e5ecfc8511526ea897f2ae1fcf9414a1))
* update module golang.org/x/net to v0.58.0 ([#244](https://github.com/d0ugal/terraform-provider-garage/issues/244)) ([2a18a07](https://github.com/d0ugal/terraform-provider-garage/commit/2a18a07e86883b05e9a2d8219c09ec3cbab245ce))
* update module google.golang.org/grpc to v1.83.1 ([#251](https://github.com/d0ugal/terraform-provider-garage/issues/251)) ([502d614](https://github.com/d0ugal/terraform-provider-garage/commit/502d614cf22a92889bdd63c74ae667d8fafc4534))
* update module google.golang.org/grpc to v1.83.2 ([#256](https://github.com/d0ugal/terraform-provider-garage/issues/256)) ([7af4d55](https://github.com/d0ugal/terraform-provider-garage/commit/7af4d55ec3f9323e8547be1041eb8a3d8cd5d5d2))

## [0.2.30](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.29...v0.2.30) (2026-08-12)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 6ac0973 ([#238](https://github.com/d0ugal/terraform-provider-garage/issues/238)) ([aabdaf9](https://github.com/d0ugal/terraform-provider-garage/commit/aabdaf911ef4cbb15d0f8fe2188f3606c5079f2b))
* update google.golang.org/genproto/googleapis/rpc digest to c8921c7 ([#239](https://github.com/d0ugal/terraform-provider-garage/issues/239)) ([c9226ba](https://github.com/d0ugal/terraform-provider-garage/commit/c9226ba4de480c81c105bc922ce468cbfa2ab480))
* update google.golang.org/genproto/googleapis/rpc digest to ec0a776 ([#240](https://github.com/d0ugal/terraform-provider-garage/issues/240)) ([d1a6819](https://github.com/d0ugal/terraform-provider-garage/commit/d1a68198ae0e8f9171fd324385f15c12350a8d0a))
* update module github.com/hashicorp/terraform-plugin-log to v0.11.0 ([#235](https://github.com/d0ugal/terraform-provider-garage/issues/235)) ([e4cfc0a](https://github.com/d0ugal/terraform-provider-garage/commit/e4cfc0a3c6a1e3890161915bb2566866e564d058))
* update module golang.org/x/mod to v0.39.0 ([#242](https://github.com/d0ugal/terraform-provider-garage/issues/242)) ([06b5dac](https://github.com/d0ugal/terraform-provider-garage/commit/06b5dac373d5334e9945cb4243444f64f2fd2b0f))
* update module golang.org/x/text to v0.41.0 ([#243](https://github.com/d0ugal/terraform-provider-garage/issues/243)) ([9902e8a](https://github.com/d0ugal/terraform-provider-garage/commit/9902e8a064f616721efe25ddbab979fcf69c364f))
* update module google.golang.org/protobuf to v1.36.12 ([#241](https://github.com/d0ugal/terraform-provider-garage/issues/241)) ([80e4997](https://github.com/d0ugal/terraform-provider-garage/commit/80e49978446affb145b666fae5ec806f53b413a1))

## [0.2.29](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.28...v0.2.29) (2026-07-30)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 0afa2a6 ([b07f153](https://github.com/d0ugal/terraform-provider-garage/commit/b07f153caf0d4af9ecdfbb606c2ec3d90619effe))
* update google.golang.org/genproto/googleapis/rpc digest to 3fe39f3 ([#230](https://github.com/d0ugal/terraform-provider-garage/issues/230)) ([606e81d](https://github.com/d0ugal/terraform-provider-garage/commit/606e81d0b6e5e20590ba2362a3a21286800ec52a))
* update google.golang.org/genproto/googleapis/rpc digest to 6c54ddd ([#232](https://github.com/d0ugal/terraform-provider-garage/issues/232)) ([bbfbe52](https://github.com/d0ugal/terraform-provider-garage/commit/bbfbe528ae9e4362dc3de3fa8834b67a33a49a44))
* update google.golang.org/genproto/googleapis/rpc digest to 7274b71 ([#228](https://github.com/d0ugal/terraform-provider-garage/issues/228)) ([e3635ab](https://github.com/d0ugal/terraform-provider-garage/commit/e3635ab774411b38028e0fa0ccf32b0e18826faf))
* update google.golang.org/genproto/googleapis/rpc digest to 8efbd57 ([#233](https://github.com/d0ugal/terraform-provider-garage/issues/233)) ([7ee2886](https://github.com/d0ugal/terraform-provider-garage/commit/7ee2886837c9e05881a3470de41c01b6b9a7a551))
* update google.golang.org/genproto/googleapis/rpc digest to b2f2020 ([#231](https://github.com/d0ugal/terraform-provider-garage/issues/231)) ([3b324d3](https://github.com/d0ugal/terraform-provider-garage/commit/3b324d3638cbcfc97a18c94fd775612d6329be22))
* update module github.com/hashicorp/terraform-registry-address to v0.5.0 ([#227](https://github.com/d0ugal/terraform-provider-garage/issues/227)) ([ac9e792](https://github.com/d0ugal/terraform-provider-garage/commit/ac9e7920aaf714332d756ecbf63b948e0b3ccb8d))
* update module github.com/mattn/go-isatty to v0.0.23 ([a8fa489](https://github.com/d0ugal/terraform-provider-garage/commit/a8fa4893ab98b94321bcf26008683a6a4e0255c6))
* update module github.com/mattn/go-isatty to v0.0.24 ([#229](https://github.com/d0ugal/terraform-provider-garage/issues/229)) ([cf73684](https://github.com/d0ugal/terraform-provider-garage/commit/cf73684262160eca13f9ecfbb11646cbf19f35f4))
* update module google.golang.org/grpc to v1.83.0 ([#234](https://github.com/d0ugal/terraform-provider-garage/issues/234)) ([9409b02](https://github.com/d0ugal/terraform-provider-garage/commit/9409b027da37f6b50bdcad012cd5408a490559fb))

## [0.2.28](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.27...v0.2.28) (2026-07-16)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to bcc9394 ([e2ac4da](https://github.com/d0ugal/terraform-provider-garage/commit/e2ac4da05baa60102bab715a51305032af892070))
* update google.golang.org/genproto/googleapis/rpc digest to e75dac1 ([139eb22](https://github.com/d0ugal/terraform-provider-garage/commit/139eb225c0e83b374f505240ba8f47afb2fa712e))
* update module google.golang.org/grpc to v1.82.1 ([6e8ec01](https://github.com/d0ugal/terraform-provider-garage/commit/6e8ec015e40ec4faf864014f0d2937b61918ccf4))

## [0.2.27](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.26...v0.2.27) (2026-07-14)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 142c488 ([b57c2fc](https://github.com/d0ugal/terraform-provider-garage/commit/b57c2fc77566a5e9d771ac68ddf7c4c17541d39f))
* update google.golang.org/genproto/googleapis/rpc digest to f5fc221 ([c469824](https://github.com/d0ugal/terraform-provider-garage/commit/c46982415c025c9065b50a4e8a586a737934e6b1))
* update google.golang.org/genproto/googleapis/rpc digest to fd8fdc4 ([d2421b7](https://github.com/d0ugal/terraform-provider-garage/commit/d2421b79df3f0897422b1c2f72865dd4f82ee859))

## [0.2.26](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.25...v0.2.26) (2026-07-09)


### Bug Fixes

* update module golang.org/x/mod to v0.38.0 ([d472e96](https://github.com/d0ugal/terraform-provider-garage/commit/d472e961cbf000a1b8ac0a27aef8ca60bb664ec7))
* update module golang.org/x/net to v0.57.0 ([0754b8f](https://github.com/d0ugal/terraform-provider-garage/commit/0754b8f45edd0cd723aa05540847dd374da07008))
* update module golang.org/x/sync to v0.22.0 ([32aa4c3](https://github.com/d0ugal/terraform-provider-garage/commit/32aa4c352d4101ba64966e003de4b6b7a1080b1b))
* update module golang.org/x/sys to v0.47.0 ([bd3f742](https://github.com/d0ugal/terraform-provider-garage/commit/bd3f742bc83cae0e7c1b17ab7761a468ab2c48d3))
* update module golang.org/x/tools to v0.48.0 ([8dc3a90](https://github.com/d0ugal/terraform-provider-garage/commit/8dc3a90bd3dd2aee1ff984aa7bf9658eeed1beaf))

## [0.2.25](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.24...v0.2.25) (2026-07-07)


### Bug Fixes

* update go toolchain directive to v1.26.5 ([8c8598c](https://github.com/d0ugal/terraform-provider-garage/commit/8c8598cf45b2b371ca8c8a12271a6e12810d8a3c))

## [0.2.24](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.23...v0.2.24) (2026-07-07)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 84412db ([50843e5](https://github.com/d0ugal/terraform-provider-garage/commit/50843e53346576eab1400c741920d5f91dab3235))
* update google.golang.org/genproto/googleapis/rpc digest to f0a9213 ([418bd62](https://github.com/d0ugal/terraform-provider-garage/commit/418bd623cfee9bcc724c79405b4636af54774d00))
* update module github.com/zclconf/go-cty to v1.19.0 ([8fdaa1e](https://github.com/d0ugal/terraform-provider-garage/commit/8fdaa1ec77683cc386904af0e4042369c68887e6))
* update module golang.org/x/text to v0.39.0 ([2eec636](https://github.com/d0ugal/terraform-provider-garage/commit/2eec6368a6274bead639d0a35747a19495424f38))

## [0.2.23](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.22...v0.2.23) (2026-07-04)


### Bug Fixes

* update module github.com/apparentlymart/go-textseg/v15 to v17 ([8ed9832](https://github.com/d0ugal/terraform-provider-garage/commit/8ed9832a99b7741e46e2518127e035c92255ba3b))
* update module github.com/apparentlymart/go-textseg/v17 to v17.0.1 ([f9581ed](https://github.com/d0ugal/terraform-provider-garage/commit/f9581ed98f22fe90ba6d016d1e8d2982922cff67))

## [0.2.22](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.21...v0.2.22) (2026-07-01)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 925bb5d ([85df833](https://github.com/d0ugal/terraform-provider-garage/commit/85df83329415d5586aae2aeb907eee18994a3512))
* update module google.golang.org/grpc to v1.82.0 ([45ef7fb](https://github.com/d0ugal/terraform-provider-garage/commit/45ef7fb8ec587d1e0b907533deaf0df232bc2589))

## [0.2.21](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.20...v0.2.21) (2026-06-25)


### Bug Fixes

* update module golang.org/x/tools to v0.47.0 ([adbf139](https://github.com/d0ugal/terraform-provider-garage/commit/adbf13947ffd1146eda5f7de628fd8e38ba44d09))

## [0.2.20](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.19...v0.2.20) (2026-06-24)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to b703f56 ([9e1bed7](https://github.com/d0ugal/terraform-provider-garage/commit/9e1bed73d53894527a0e549ea3a59e10ecfef5d4))

## [0.2.19](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.18...v0.2.19) (2026-06-18)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 87f3d3e ([a84f145](https://github.com/d0ugal/terraform-provider-garage/commit/a84f1458714176af46bfa6a5f233a62b3fbcb38d))

## [0.2.18](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.17...v0.2.18) (2026-06-15)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 62b3387 ([16e5b48](https://github.com/d0ugal/terraform-provider-garage/commit/16e5b480f6b5bcec12a4d3f94e5d084d4c519e95))

## [0.2.17](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.16...v0.2.17) (2026-06-12)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 4308a22 ([465978e](https://github.com/d0ugal/terraform-provider-garage/commit/465978e898684f2cea1d9f1da437275eee5acefe))
* update google.golang.org/genproto/googleapis/rpc digest to 7ab31c2 ([806e5e7](https://github.com/d0ugal/terraform-provider-garage/commit/806e5e7782c9c0f0a27b471694a03d068603db92))
* update module golang.org/x/mod to v0.37.0 ([33d5769](https://github.com/d0ugal/terraform-provider-garage/commit/33d57694172e9886e0f63450f84cb40ab60978e6))
* update module golang.org/x/net to v0.56.0 ([6110fd8](https://github.com/d0ugal/terraform-provider-garage/commit/6110fd8948cbe54170842e591b3f061b7f8a2408))
* update module golang.org/x/sync to v0.21.0 ([d54f930](https://github.com/d0ugal/terraform-provider-garage/commit/d54f930a949a874bea94fbe4d0cc24b7e5c95429))
* update module golang.org/x/sys to v0.46.0 ([ba606c3](https://github.com/d0ugal/terraform-provider-garage/commit/ba606c37799d51f5fe705ba1c7cfefc96f622380))
* update module golang.org/x/text to v0.38.0 ([8945a89](https://github.com/d0ugal/terraform-provider-garage/commit/8945a8943a9a963fc776f35a3f52ddf7e583a774))
* update module golang.org/x/tools to v0.46.0 ([6fb5630](https://github.com/d0ugal/terraform-provider-garage/commit/6fb5630a984d1b4272bd8e41d673ea66e836e6ef))

## [0.2.16](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.15...v0.2.16) (2026-06-03)


### Bug Fixes

* update go toolchain directive to v1.26.4 ([bfde8d0](https://github.com/d0ugal/terraform-provider-garage/commit/bfde8d0885c8e73a7dfe099ba3941179df277f2c))

## [0.2.15](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.14...v0.2.15) (2026-05-29)


### Bug Fixes

* update module github.com/mattn/go-colorable to v0.1.15 ([08638c7](https://github.com/d0ugal/terraform-provider-garage/commit/08638c795f01fcd53ea7f9153863bb5be11af337))

## [0.2.14](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.13...v0.2.14) (2026-05-26)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 0a33c5d ([c227ac0](https://github.com/d0ugal/terraform-provider-garage/commit/c227ac0185ac658df2db42dba20f80ac18e3d055))
* update google.golang.org/genproto/googleapis/rpc digest to 3dc84a4 ([3233106](https://github.com/d0ugal/terraform-provider-garage/commit/32331067955b5f25a3cd968e1ea0ed4a4c1a2256))
* update google.golang.org/genproto/googleapis/rpc digest to 7f3bc5b ([752024d](https://github.com/d0ugal/terraform-provider-garage/commit/752024d27a766751f0ba0a2b57ea149d377e6f6c))
* update google.golang.org/genproto/googleapis/rpc digest to 9641223 ([3a27131](https://github.com/d0ugal/terraform-provider-garage/commit/3a27131833eb12d53586c6c584daaa602f171051))

## [0.2.13](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.12...v0.2.13) (2026-05-22)


### Bug Fixes

* update module golang.org/x/sys to v0.45.0 ([ed6583f](https://github.com/d0ugal/terraform-provider-garage/commit/ed6583f50842550854d2acd2db8f3a467adfbc6b))

## [0.2.12](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.11...v0.2.12) (2026-05-19)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 037a81a ([1ab31c4](https://github.com/d0ugal/terraform-provider-garage/commit/1ab31c49026ffcec394b05a77d584f13c5e23039))

## [0.2.11](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.10...v0.2.11) (2026-05-14)


### Bug Fixes

* update module google.golang.org/grpc to v1.81.1 ([54a116e](https://github.com/d0ugal/terraform-provider-garage/commit/54a116e6265b52ac5518470936e4aa7be3fb8933))

## [0.2.10](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.9...v0.2.10) (2026-05-11)


### Bug Fixes

* update go toolchain directive to v1.26.3 ([65dd816](https://github.com/d0ugal/terraform-provider-garage/commit/65dd816df49c9c4128fa06d2ca36ff43518a35c3))
* update google.golang.org/genproto/googleapis/rpc digest to 3700d41 ([7fd1d4d](https://github.com/d0ugal/terraform-provider-garage/commit/7fd1d4d36fa6a7e52158f0c726ebced848b82100))
* update google.golang.org/genproto/googleapis/rpc digest to 60b97b3 ([cc95f50](https://github.com/d0ugal/terraform-provider-garage/commit/cc95f500b34ee94fc0dbf5a3055cf956eb19c693))
* update module golang.org/x/mod to v0.36.0 ([23f1f6f](https://github.com/d0ugal/terraform-provider-garage/commit/23f1f6fc789ab4724d517d846997ef49347f5519))
* update module golang.org/x/net to v0.54.0 ([7683528](https://github.com/d0ugal/terraform-provider-garage/commit/76835288ab336859ec90d4b941625f8ac3b8b5d3))
* update module golang.org/x/sys to v0.44.0 ([c44fd59](https://github.com/d0ugal/terraform-provider-garage/commit/c44fd593017f27240f70f4fc9241e2d4e62021bf))
* update module golang.org/x/text to v0.37.0 ([37f2d15](https://github.com/d0ugal/terraform-provider-garage/commit/37f2d1524f641c8d6fb5c40ce4dbb4d487ab85a0))
* update module golang.org/x/tools to v0.45.0 ([ab4abae](https://github.com/d0ugal/terraform-provider-garage/commit/ab4abaea04d4a9e3c9e6bd685a2de22d4d372352))

## [0.2.9](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.8...v0.2.9) (2026-05-04)


### Bug Fixes

* update module google.golang.org/grpc to v1.81.0 ([f434e04](https://github.com/d0ugal/terraform-provider-garage/commit/f434e04114bd05f72e1163d28e86dac4cb9c500b))

## [0.2.8](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.7...v0.2.8) (2026-04-29)


### Bug Fixes

* update module github.com/hashicorp/go-plugin to v1.8.0 ([bc1b4b6](https://github.com/d0ugal/terraform-provider-garage/commit/bc1b4b6cd92994f877c0e15d69f0f92bd2723768))

## [0.2.7](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.6...v0.2.7) (2026-04-28)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to 7cedc36 ([99768ee](https://github.com/d0ugal/terraform-provider-garage/commit/99768ee6cf6edb3768e2c3b19ad58041b7918788))
* update module github.com/hashicorp/terraform-plugin-sdk/v2 to v2.40.1 ([e103ef2](https://github.com/d0ugal/terraform-provider-garage/commit/e103ef29a34ee50abb622ac463e82d8ac81b9883))

## [0.2.6](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.5...v0.2.6) (2026-04-27)


### Bug Fixes

* update module github.com/mattn/go-isatty to v0.0.22 ([999e8bd](https://github.com/d0ugal/terraform-provider-garage/commit/999e8bd5cda52626113eab353b5a113866c9a044))

## [0.2.5](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.4...v0.2.5) (2026-04-23)


### Bug Fixes

* update git.deuxfleurs.fr/garage-sdk/garage-admin-sdk-golang digest to 1fad3da ([7fb1937](https://github.com/d0ugal/terraform-provider-garage/commit/7fb1937fcd8658efd469c28d76217e983e13e68e))

## [0.2.4](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.3...v0.2.4) (2026-04-20)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to e10c466 ([fa43187](https://github.com/d0ugal/terraform-provider-garage/commit/fa431871b6495d9bb226a8152860d93e159c4103))

## [0.2.3](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.2...v0.2.3) (2026-04-17)


### Bug Fixes

* update module golang.org/x/tools to v0.44.0 ([8a48741](https://github.com/d0ugal/terraform-provider-garage/commit/8a48741073180b4bec129dec7b804eb70c7e49a8))
* update module google.golang.org/grpc to v1.80.0 ([fbd2ac7](https://github.com/d0ugal/terraform-provider-garage/commit/fbd2ac753b38bd21e2f5d2bd37357fc920d416cf))

## [0.2.2](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.1...v0.2.2) (2026-04-17)


### Bug Fixes

* update dependency go to v1.26.2 ([57c9516](https://github.com/d0ugal/terraform-provider-garage/commit/57c9516124e14f51de8e2c848fdbf0711de51e1e))
* update module github.com/fatih/color to v1.19.0 ([1b1b1f1](https://github.com/d0ugal/terraform-provider-garage/commit/1b1b1f10a4528661b36d9c1014df3ccd3cae3d07))
* update module github.com/hashicorp/go-version to v1.9.0 ([773d84d](https://github.com/d0ugal/terraform-provider-garage/commit/773d84d4cff6b517d913a4ff5c009f4d078628b6))
* update module github.com/mattn/go-isatty to v0.0.21 ([99ef7c2](https://github.com/d0ugal/terraform-provider-garage/commit/99ef7c2019ae629f85624acffb0e5d711dbe3278))
* update module github.com/zclconf/go-cty to v1.18.1 ([8f08989](https://github.com/d0ugal/terraform-provider-garage/commit/8f089898877971a4accfe83f44fd255f237f4be9))
* update module golang.org/x/mod to v0.35.0 ([bee92c9](https://github.com/d0ugal/terraform-provider-garage/commit/bee92c972d29ef1b9b48c10da19a0d2f7504a8a2))
* update module golang.org/x/net to v0.53.0 ([ef0ca5f](https://github.com/d0ugal/terraform-provider-garage/commit/ef0ca5f180505e0791d4e8ba130eb4c7c7db973d))

## [0.2.1](https://github.com/d0ugal/terraform-provider-garage/compare/v0.2.0...v0.2.1) (2026-04-16)


### Bug Fixes

* update google.golang.org/genproto/googleapis/rpc digest to afd174a ([b0b38a0](https://github.com/d0ugal/terraform-provider-garage/commit/b0b38a08977ca26d0963edf95baff55fb3043faa))
* update module github.com/apparentlymart/go-textseg/v15 to v16 ([4d3587c](https://github.com/d0ugal/terraform-provider-garage/commit/4d3587cf780d62d91d6a709d36986fdc0491e020))
* update module google.golang.org/appengine to v2 ([fcdd467](https://github.com/d0ugal/terraform-provider-garage/commit/fcdd467c4c56955687fc49c91e1be0d157e2ccba))

## [0.2.0](https://github.com/d0ugal/terraform-provider-garage/compare/v0.1.0...v0.2.0) (2026-04-03)


### Features

* support website access ([4994326](https://github.com/d0ugal/terraform-provider-garage/commit/4994326cfb9f6f778e3516df9a444b4b119bbef4))

## [0.1.0](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.19...v0.1.0) (2026-04-01)


### Features

* document bucket quota support in README ([60bfff9](https://github.com/d0ugal/terraform-provider-garage/commit/60bfff98586936a985fd89759c539397eefb354c))

## [0.0.19](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.18...v0.0.19) (2026-04-01)


### Reverts

* remove broken commitlint CI ([3cdc95f](https://github.com/d0ugal/terraform-provider-garage/commit/3cdc95f44b67d6d2adcd1cacb18a82d0c7a018da))

## [0.0.18](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.17...v0.0.18) (2026-03-30)


### Bug Fixes

* typo and missing error handling in bucket_key importer ([f2348c9](https://github.com/d0ugal/terraform-provider-garage/commit/f2348c9c8f6ee10968032e874c9dc52ac742552e))

## [0.0.17](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.16...v0.0.17) (2026-03-19)


### Bug Fixes

* update git.deuxfleurs.fr/garage-sdk/garage-admin-sdk-golang digest to 694c0d6 ([113a31a](https://github.com/d0ugal/terraform-provider-garage/commit/113a31a2ecd90ec531a02d0e0f906095de08ad49))
* update google.golang.org/genproto/googleapis/rpc digest to 0b37fe3 ([03ef737](https://github.com/d0ugal/terraform-provider-garage/commit/03ef73799f56a9dc2b7b9d59fecf575a2f6408d2))
* update google.golang.org/genproto/googleapis/rpc digest to 33aa9e5 ([c05a243](https://github.com/d0ugal/terraform-provider-garage/commit/c05a243d36e31fc04fe12c8d4d88a72d2a4014a8))
* update google.golang.org/genproto/googleapis/rpc digest to 84a4fc4 ([ee75282](https://github.com/d0ugal/terraform-provider-garage/commit/ee752821454a052bbf8a33afc1baf579bfa333c1))
* update google.golang.org/genproto/googleapis/rpc digest to a57be14 ([51d1f23](https://github.com/d0ugal/terraform-provider-garage/commit/51d1f23034f5ab7e13106cb4295790613f177345))
* update google.golang.org/genproto/googleapis/rpc digest to cd36c79 ([6ae4619](https://github.com/d0ugal/terraform-provider-garage/commit/6ae4619b8b88709504578ab772bb2e5d3c6fcce6))
* update google.golang.org/genproto/googleapis/rpc digest to d00831a ([31ec32b](https://github.com/d0ugal/terraform-provider-garage/commit/31ec32b33e413fdba09669f038fd840c819cdb05))
* update google.golang.org/genproto/googleapis/rpc digest to e3a33c9 ([19ff700](https://github.com/d0ugal/terraform-provider-garage/commit/19ff7007902adb7c5ba7421ce5b1d11ac3cf9f95))
* update google.golang.org/genproto/googleapis/rpc digest to e463d84 ([a0ddd70](https://github.com/d0ugal/terraform-provider-garage/commit/a0ddd70486744b96efa600e80e1562b4598140dd))
* update module github.com/agext/levenshtein to v1.2.3 ([4f3ed25](https://github.com/d0ugal/terraform-provider-garage/commit/4f3ed25710bf98922dd5bedcc6f05a39e3b4178a))
* update module github.com/apparentlymart/go-textseg/v15 to v16 ([060af6e](https://github.com/d0ugal/terraform-provider-garage/commit/060af6ef6834f509fb6b4a1fe3383b1e1eeeb244))
* update module github.com/fatih/color to v1.18.0 ([7967c59](https://github.com/d0ugal/terraform-provider-garage/commit/7967c594e3f0bf5b2fdc688d915f92ce70951f04))
* update module github.com/hashicorp/terraform-plugin-go to v0.30.0 ([9e59fb8](https://github.com/d0ugal/terraform-provider-garage/commit/9e59fb8470d71a23ec48c8652c6aa8f76767b6a3))
* update module github.com/hashicorp/terraform-plugin-sdk/v2 to v2.39.0 ([528f14d](https://github.com/d0ugal/terraform-provider-garage/commit/528f14dfe1873dfc9b94e6c95b29d7f26b607d26))
* update module github.com/hashicorp/terraform-plugin-sdk/v2 to v2.40.0 ([989d8a1](https://github.com/d0ugal/terraform-provider-garage/commit/989d8a1857b37ede7fb5319b2605077381f06dd2))
* update module github.com/hashicorp/terraform-svchost to v0.2.1 ([add0d8c](https://github.com/d0ugal/terraform-provider-garage/commit/add0d8c769266c3b993c35d31b4375b165810274))
* update module github.com/mattn/go-colorable to v0.1.14 ([6284394](https://github.com/d0ugal/terraform-provider-garage/commit/628439406a06c2d4bedf833f727e8d013ad399a3))
* update module github.com/oklog/run to v1.2.0 ([eb771aa](https://github.com/d0ugal/terraform-provider-garage/commit/eb771aaef210a9f7df792eab69f89a4cfdc866cb))
* update module github.com/zclconf/go-cty to v1.18.0 ([5cf2bf0](https://github.com/d0ugal/terraform-provider-garage/commit/5cf2bf0f87cd73470455bf83290fc5fb42b47ddc))
* update module golang.org/x/mod to v0.34.0 ([b7967b6](https://github.com/d0ugal/terraform-provider-garage/commit/b7967b678a644f0ff2c5517c10d93e73e61fc045))
* update module golang.org/x/net to v0.52.0 ([a6781c5](https://github.com/d0ugal/terraform-provider-garage/commit/a6781c5a95b59d52cce7d59e7a3446247d8d7cce))
* update module golang.org/x/tools to v0.43.0 ([c1ff3e2](https://github.com/d0ugal/terraform-provider-garage/commit/c1ff3e29bc06d4b55ca46c57668047c7e48390f3))
* update module google.golang.org/appengine to v2 ([8276e37](https://github.com/d0ugal/terraform-provider-garage/commit/8276e3739ddf4b72902f0a99fe213f1cbbd6a6ee))
* update module google.golang.org/grpc to v1.79.2 ([d4d6fe8](https://github.com/d0ugal/terraform-provider-garage/commit/d4d6fe8da5b6c8ed4fc0aa6d44e2c19f511d5cee))
* update module google.golang.org/grpc to v1.79.3 ([34ccf16](https://github.com/d0ugal/terraform-provider-garage/commit/34ccf16c404491a0debcf1f496bb11340f6da68f))
* update module google.golang.org/protobuf to v1.36.11 ([5f74da1](https://github.com/d0ugal/terraform-provider-garage/commit/5f74da1726d83c5795004c3b9d6e869d6de271fc))

## [0.0.16](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.15...v0.0.16) (2025-11-20)


### Bug Fixes

* correct protocol version in manifest to 5.0 only ([5b362a2](https://github.com/d0ugal/terraform-provider-garage/commit/5b362a2f4362905cccf9bcc4212a70707d607a09))

## [0.0.15](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.14...v0.0.15) (2025-11-20)


### Bug Fixes

* pass GPG passphrase to GoReleaser signing ([40eba09](https://github.com/d0ugal/terraform-provider-garage/commit/40eba09e5a78dc0dd4f282bcc14ce99f68c9cb5d))

## [0.0.14](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.13...v0.0.14) (2025-11-20)


### Bug Fixes

* add --pinentry-mode loopback and GPG_TTY for GPG signing in CI ([f79a23d](https://github.com/d0ugal/terraform-provider-garage/commit/f79a23d8c02b799de7d08e4b22530d1d4ade9cc2))

## [0.0.13](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.12...v0.0.13) (2025-11-20)


### Bug Fixes

* match Grafana provider release pattern exactly ([3b19fc0](https://github.com/d0ugal/terraform-provider-garage/commit/3b19fc030bfbf2fa7038313fb0a165f5e18ace24))
* match Grafana provider release pattern exactly ([8a19e83](https://github.com/d0ugal/terraform-provider-garage/commit/8a19e838c93680f79c4dcde52aae4e75c5053140))

## [0.0.12](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.11...v0.0.12) (2025-11-20)


### Bug Fixes

* add binary format archives to match Grafana provider pattern ([2e48006](https://github.com/d0ugal/terraform-provider-garage/commit/2e4800679a613526c66b76f9cabdd530efa569c9))

## [0.0.11](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.10...v0.0.11) (2025-11-20)


### Bug Fixes

* **ci:** prevent dev-build from running on PRs and fix YAML syntax ([2626716](https://github.com/d0ugal/terraform-provider-garage/commit/26267168ac17164279c452b4c21121a256ffb028))

## [0.0.10](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.9...v0.0.10) (2025-11-20)


### Bug Fixes

* resolve YAML linting issues ([06846fc](https://github.com/d0ugal/terraform-provider-garage/commit/06846fc86ac8ec915b7b3acc384f5b5919b6b962))
* resolve YAML linting issues ([7cf1417](https://github.com/d0ugal/terraform-provider-garage/commit/7cf1417fa8d775aa26bc8301e3b9f361136c40bd))

## [0.0.9](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.8...v0.0.9) (2025-11-17)


### Bug Fixes

* test release ([237a153](https://github.com/d0ugal/terraform-provider-garage/commit/237a15373b880a4ab8a513ec460c16cffab35a88))

## [0.0.8](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.7...v0.0.8) (2025-11-17)


### Bug Fixes

* test release ([ec3d3bb](https://github.com/d0ugal/terraform-provider-garage/commit/ec3d3bb324814236aaf2c49a08a0345aa4ad832a))

## [0.0.7](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.6...v0.0.7) (2025-11-17)


### Bug Fixes

* use bash wrapper script for GPG signing with passphrase ([6c2cbc4](https://github.com/d0ugal/terraform-provider-garage/commit/6c2cbc4bed3154c27a2194be7ab0f4c5c526e00f))

## [0.0.6](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.5...v0.0.6) (2025-11-17)


### Bug Fixes

* provide GPG passphrase to GoReleaser for signing ([54dbc5b](https://github.com/d0ugal/terraform-provider-garage/commit/54dbc5b484f3998830e81a92624b0a6bf4181c62))

## [0.0.5](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.4...v0.0.5) (2025-11-17)


### Bug Fixes

* configure GPG for non-interactive signing in CI ([4ba876f](https://github.com/d0ugal/terraform-provider-garage/commit/4ba876f8fa423d42a352a31e6aa4b7775e4a9690))

## [0.0.4](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.3...v0.0.4) (2025-11-17)


### Bug Fixes

* update GoReleaser config to version 2 and fix GPG signing ([f7dc6f7](https://github.com/d0ugal/terraform-provider-garage/commit/f7dc6f70105e036bbd76566447f9fb85e0f5ba20))

## [0.0.3](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.2...v0.0.3) (2025-11-17)


### Bug Fixes

* lint ([6a6ec1b](https://github.com/d0ugal/terraform-provider-garage/commit/6a6ec1b53b1de72b22505fb605255866532c589c))

## [0.0.2](https://github.com/d0ugal/terraform-provider-garage/compare/v0.0.1...v0.0.2) (2025-11-16)


### Bug Fixes

* test release please ([46ed768](https://github.com/d0ugal/terraform-provider-garage/commit/46ed768bd440ce25f40d4d899fa85101a1e00eda))
