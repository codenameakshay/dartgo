# build_runner cold-run profile

## Conclusion

- **Most of a cold CI run is fixed startup, not code generation.** On a fresh checkout, `dart run build_runner build` spends 58–86% of its wall time on two startup steps:
  - `dart run` compiles the build_runner command-line tool: about 8 s.
  - build_runner generates and AOT-compiles the build script: 42–53 s.
- **Analyzer resolution takes most of the rest: 12–36%.** This includes resolving the Flutter SDK and the dependencies.
- **Startup plus resolution is 94–99% of the cold run.**
- **Builder code, including dart_style formatting, is 0.2–3.6%.** Bookkeeping (asset graph, file I/O, state) is 1–2%.
- **Ceiling for a native port:** if the Go version needs neither the Dart VM nor the Dart analyzer, a cold run would drop from 60–97 s to roughly 1–5 s. That is about **20–60× on these projects**: about 60× on the small ones and about 18× on lichess. If the Go side has to resolve types the way the analyzer does (Flutter SDK and dependencies), most of the gain past the compile step (about 50 s) is gone. The speedup depends on how much type information each generator really needs.
- **Coverage is the real limit.** Out of 25 well-known open-source apps:
  - latest json_serializable alone fully covers 0;
  - adding freezed covers 2;
  - adding mockito covers 3.
  Most apps also use drift_dev, riverpod_generator, hive, built_value or other builders. Any unsupported builder forces the full build_runner fallback, and that fallback pays the full startup cost.
- **Cheaper alternatives exist today:**
  - Caching `.dart_tool/build` between CI runs makes a no-op build take 1.8–4.2 s.
  - `--force-jit` cuts a small project's cold run by about 20 s, because the JIT compile takes about 8 s instead of about 44 s for AOT. It made the large project slower (see caveats).

## Environment

- Linux 7.0.0-1017-oracle, aarch64, Neoverse-N1, 4 cores (`nproc` 4), 23 GiB RAM, 11 GiB swap. The machine is shared with other workloads.
- Flutter 3.50.1 (framework ae9b586f34, engine 51379e6df4), Dart 3.14.0. I cloned it fresh because the Flutter on PATH was 3.47.4.
- Timing used GNU time: `/usr/bin/time -f '%e %M'`. I ran one build at a time.
- The pub cache was warm, so I did not time downloads. `flutter pub get` itself took 7–38 s and is not counted.
- build_runner 2.16.2 and 2.17.1 ignore `--delete-conflicting-outputs` and `--log-performance` (both were removed). I used `--verbose-durations` instead. It reports the time of each builder, split into these buckets: analyzing, sdk, resolving, reading, building, tracking.

## Projects

| Project | Repo @ SHA | Builders | Generated files |
|---|---|---|---|
| pana (package) | dart-lang/pana @ c28a7c4280c5afbc274a8eecd3000dc9e8b685e1 | json_serializable | 5 `.g.dart` (487 lines) |
| webview_flutter_android (plugin) | flutter/packages @ 7d065351ca5567e831a98f91da8efbb624d13a2c, `packages/webview_flutter/webview_flutter_android` | mockito | 5 `.mocks.dart` (about 12k lines) |
| compass_app (sample app) | flutter/samples @ a5bccd247163b1017d2eb9320cf3b94a95ccfb5e, `compass_app/app` | freezed + json_serializable | 11 `.freezed.dart` + 11 `.g.dart` (3.7k lines) |
| lichess mobile (real app) | lichess-org/mobile @ f480b38928103f3ba6d5679e34cf544093e42963 | freezed + json_serializable | 114 `.freezed.dart` + 48 `.g.dart` (82.5k lines, not committed) |

- **compass_app:** it is a member of a pub workspace whose other members are not in the sparse checkout. I removed `resolution: workspace` in the local clone only, so it resolves on its own.
- **pana, webview and compass do not commit `pubspec.lock`.** Their versions are what pub resolved on 2026-12-03.
- **Skipped (not tried):**
  - immich mobile pins Flutter 3.47.9, and its builders (freezed 3, drift_dev, auto_route_generator) would not be covered anyway.
  - hiddify uses build_runner 2.4 with analyzer 7.

## Results

Each value is the median of 3 runs. `--force-jit` ran once.

| Project | Cold | Cold peak RSS | `--only-check` | Warm no-op | Incremental (1 edit) | Cold `--force-jit` |
|---|---|---|---|---|---|---|
| pana | 60.6 s | 667 MB | 58.7 s | 1.8 s | 7.2 s | 39.9 s |
| webview_flutter_android | 61.0 s | 669 MB | 60.1 s | 1.8 s | 8.8 s | 42.5 s |
| compass_app | 71.8 s | 1346 MB | 70.8 s | 2.5 s | 18.2 s | 62.1 s |
| lichess | 97.1 s* | 1960 MB | 122.5 s* | 4.2 s* | 47.1 s* | 163.5 s* |

\* Taken while other jobs pushed the load average to 3–10. Lichess cold run 1, at load 2, took 89.2 s.

How each mode was run:
- **Cold:** `git clean -fdx`, then `pub get`, then `dart run build_runner build`.
- **`--only-check`:** generated files present on disk, `.dart_tool` deleted, then `pub get`. All four projects were already on build_runner 2.16 or later, so no upgrade was needed. It costs the same as a cold build: check mode still compiles, resolves and generates everything, and only skips the writes.
- **Incremental:**
  - pana: added a field to a `@JsonSerializable` class.
  - compass: added a field to the freezed `Continent`.
  - lichess: added a field to the freezed and json `GameSeek`.
  - webview: added a method to the mocked `AndroidNavigationDelegate`.
  Each edit was reverted after its timed run.
- **Lichess incremental (47 s) is almost all re-analysis: 35 s.** Analyzer state does not survive between processes, so one changed field costs about half a cold build.

## Phase breakdown (cold, median run)

| Phase | pana | webview | compass | lichess |
|---|---|---|---|---|
| `dart run` compiles the build_runner CLI | 8.2 s (14%) | 7.7 s (13%) | 8.0 s (11%) | 8.8 s (9%) |
| Build script generation + AOT compile | 44.1 s (73%) | 43.7 s (72%) | 44.4 s (62%) | 47.4 s (49%) |
| Analyzer resolution (analyzing + sdk + resolving + reading) | 7.3 s (12%) | 8.6 s (14%) | 18.3 s (25%) | 35.4 s (36%) |
| Builder code incl. dart_style ("building") | 0.15 s (0.2%) | 0.31 s (0.5%) | 0.16 s (0.2%) | 3.5 s (3.6%) |
| Other (asset graph, I/O, state) | 0.8 s (1.3%) | 0.8 s (1.3%) | 1.0 s (1.4%) | 2.0 s (2.1%) |
| **Total wall** | 60.6 s | 61.0 s | 71.8 s | 97.1 s |
| **Startup + resolution** | **98%** | **98%** | **98%** | **94%** |

How each phase was measured:
- **`dart run` overhead:** wall time minus the "Built in" time that build_runner reports. A separate cold `dart run build_runner help` confirms it: 7.4–8.1 s, and 10.5–11.8 s for lichess under load.
- **dart_style on its own:** I ran `dart format --output=none` on all generated files.
  - pana: 0.17 s (487 lines)
  - compass: 0.24 s (3.7k lines)
  - webview: 0.41 s (12.1k lines)
  - lichess: 2.3 s (82.5k lines)
  These include about 0.1 s of VM startup. Formatting is probably most of lichess's 3.5 s of "building". For byte-identical output, a port must match dart_style exactly, but formatting is not where the time goes.
- **JIT vs AOT:** the JIT compile takes 7.7–12.3 s instead of 42–53 s for AOT. But the analyzer runs 2–3× slower under JIT: pana 8.8 s analyzing plus 7.8 s sdk, against 4.3 s plus 1.9 s under AOT. JIT wins on small projects. On lichess it lost (163 s vs 97 s), though that run was under load 9.7.

## Per-builder share (cold, builder-phase time)

| Project | Builder shares | Own code ("building") |
|---|---|---|
| pana | json_serializable 99.7%, combining_builder 0.3% | json 0.15 s |
| webview | mockito 100% | mockito 0.16–0.31 s |
| compass | json_serializable 88%, freezed 12%, combining_builder 0.2% | 0.16 s in total |
| lichess | freezed 89%, json_serializable 10%, combining_builder 0.5% | freezed 2.1–2.7 s, json 0.46–0.58 s, combining 0.14–0.19 s |

- Whichever builder runs first and asks for resolved types pays for resolving the SDK and the dependencies. That is json_serializable in compass and freezed in lichess. So the shares mostly show who resolves first, not how heavy the generator is.
- The builders' own code is under 4% of the cold run in every project.

## Version census

### Benchmarked projects (resolved pubspec.lock) vs latest on pub.dev

| Package | Latest (2026-12-03) | pana | webview | compass | lichess |
|---|---|---|---|---|---|
| build_runner | 2.17.1 | 2.16.2 | 2.16.2 | 2.17.1 | 2.17.1 |
| build | 5.0.0 | 4.0.11 | 4.0.11 | 5.0.0 | 5.0.0 |
| source_gen | 4.3.1 | 4.3.1 | 4.3.1 | 4.3.1 | 4.3.1 |
| analyzer | 14.7.0 | 14.7.0 | 14.7.0 | 14.7.0 | 14.7.0 |
| dart_style | 3.1.14 | 3.1.14 | 3.1.14 | 3.1.14 | 3.1.14 |
| json_serializable | 6.15.2 | 6.15.2 | – | 6.15.2 | 6.15.2 |
| json_annotation | 4.12.0 | 4.12.0 | 4.12.0 | 4.12.0 | 4.12.0 |
| freezed | 4.0.3 | – | – | 4.0.3 | 4.0.3 |
| freezed_annotation | 3.1.0 | – | – | 3.1.0 | 3.1.0 |
| mockito | 5.8.1 | – | 5.8.1 | – | – |
| riverpod_generator | 4.0.10 | – | – | – | – |

Other builders: webview also uses pigeon 27.3.2, but pigeon is a CLI tool, not a build_runner builder.

### Census: 25 open-source apps with a committed pubspec.lock

Lockfiles came from raw.githubusercontent.com at each repo's default-branch HEAD on 2026-12-03. Only direct dependencies are counted. For workspace-root lockfiles (localsend, ente, devtools, neon), I counted every builder present in the lock.

| Repo | build_runner | Builders (✓ = latest major) |
|---|---|---|
| immich-app/immich (mobile) | 2.15.1 | freezed 3.2.5 ✗, auto_route_generator 10.5 ✓, drift_dev 2.34 ✓ |
| lichess-org/mobile | 2.17.1 | json_serializable 6.15.2 ✓, freezed 4.0.3 ✓ |
| hiddify/hiddify-app | 2.4.15 | json 6.9.5 ✓, freezed 2.5.8 ✗, riverpod_generator 2.6.4 ✗, drift_dev ✓, flutter_gen_runner ✓, slang_build_runner ✓, dart_mappable_builder ✓ |
| AppFlowy (appflowy_flutter) | 2.4.14 | json 6.9.0 ✓, freezed 2.5.7 ✗, envied_generator ✓ |
| localsend/localsend | 2.15.1 | freezed 3.2.5 ✗, mockito 5.6.4 ✓, flutter_gen_runner ✓, slang_build_runner ✓, dart_mappable_builder ✓ |
| ente-io/ente (mobile) | 2.13.1 | json 6.11.2 ✓, freezed 3.2.3 ✗, mockito 5.5.1 ✓ |
| rustdesk (flutter) | 2.4.13 | freezed 2.5.7 ✗ |
| Predidit/Kazumi | 2.15.0 | hive_ce_generator ✓, mobx_codegen ✓ |
| guozhigq/pilipala | 2.4.8 | hive_generator ✓ |
| Notsfsssf/pixez-flutter | 2.16.2 | json 6.15.2 ✓, freezed 4.0.3 ✓, riverpod_generator 4.0.10 ✓, mobx_codegen ✓ |
| lollipopkit/flutter_server_box | 2.17.1 | json ✓, freezed ✓, riverpod_generator ✓, drift_dev ✓ |
| Chevey339/kelivo | 2.15.1 | drift_dev ✓ |
| jmshrv/finamp | 2.5.4 | json ✓, riverpod_generator 2.6.5 ✗, hive_ce_generator ✓, isar_generator ✓, flutter_gen_runner ✓, chopper_generator ✓ |
| simonoppowa/OpenNutriTracker | 2.15.1 | json 6.14.1 ✓, mockito 5.6.4 ✓, hive_ce_generator ✓, envied_generator ✓ |
| foss42/apidash | 2.11.1 | json 6.13.0 ✓, freezed 3.2.5 ✗ |
| LinwoodDev/Butterfly (app) | 2.17.1 | json 6.15.2 ✓, freezed 4.0.3 ✓ |
| Thunder-app/thunder | 2.17.1 | freezed 4.0.3 ✓, drift_dev ✓ |
| wger-project/flutter | 2.16.2 | json ✓, freezed ✓, mockito ✓, riverpod_generator ✓, drift_dev ✓ |
| zulip/zulip-flutter | 2.16.1 | json 6.14.1 ✓, drift_dev ✓ |
| MixinNetwork/flutter-app | 2.16.2 | json 6.15.2 ✓, drift_dev ✓ |
| ubuntu/app-center | 2.16.1 | json 6.14.1 ✓, freezed 4.0.2 ✓, mockito 5.8.1 ✓, riverpod_generator 4.0.9 ✓ |
| flutter/devtools | 2.16.2 | mockito 5.8.1 ✓ |
| authpass/authpass | 2.16.2 | json ✓, freezed ✓, mockito ✓, built_value_generator ✓, analytics_event_gen ✓ |
| nextcloud/neon | 2.5.4 | built_value_generator ✓, go_router_builder 3.0.0 ✗ |
| invoiceninja/admin-portal | 2.7.0 | built_value_generator ✓, navigation_builder ✓ |

How often each builder appears:

| Builder | Projects (of 25) |
|---|---|
| json_serializable | 15 |
| freezed | 15 |
| drift_dev | 8 |
| mockito | 7 |
| riverpod_generator | 6 |
| built_value_generator | 3 |
| hive_ce_generator | 3 |
| flutter_gen_runner | 3 |
| others | 1–2 each |

Versions in use:
- **json_serializable:** all 15 users are on major 6, but only 7 are on the latest minor (6.15). Major 6 has existed since 2021, so "latest major" is a loose target.
- **freezed:** 8 users on 4.x, 4 on 3.x, 3 on 2.x.
- **mockito:** all 7 users on major 5; 4 on 5.8.
- **build_runner:** 11 of 25 are on 2.16 or later.
- **analyzer majors:** 14 (11 projects), 10 (4), 7 (3), 6 (3), 8 (2), 12 (1), 13 (1). Older generator versions run on older analyzers, so byte-identical output needs one target per generator version.
- **No committed `.g.dart`:** 10 of 25 (for example immich, lichess, AppFlowy, hiddify, pixez, thunder, rustdesk). These most likely generate code in CI on every run, so the cold run is exactly what their CI pays.

### Coverage: projects whose builders are all supported

| Supported set | Latest major | Latest minor | Any version |
|---|---|---|---|
| json_serializable | 0/25 | 0/25 | 0/25 |
| + freezed | 2/25 | 2/25 | 4/25 |
| + mockito | 3/25 | 3/25 | 6/25 |
| + riverpod_generator | 4/25 | – | – |
| + riverpod_generator + drift_dev | 10/25 | – | – |

Of the 4 benchmarked projects, 1 is covered by json_serializable alone, 3 by adding freezed, and 4 by adding mockito. I picked them to cover those builders, so this is not a fair sample.

### `.g.dart` files that combine more than one builder

| Where | Result |
|---|---|
| Benchmarked projects | 0 combined files: pana 0/5, compass 0/11, lichess 0/48. json_serializable is the only shared-part builder there, and freezed writes its own `.freezed.dart`. webview has no build_runner `.g.dart` (its `android_webkit.g.dart` is from pigeon). |
| Census repos that commit `.g.dart` | Combined files in 2 of 15 repos. OpenNutriTracker: 14 of 29 (json_serializable + the hive adapter generator). finamp: 4 of 16 (riverpod + isar, hive and a custom generator). |

Many single-builder `.g.dart` files come from riverpod_generator: 33 in server_box and 27 in wger.

## Caveats

- **One shared ARM machine.** Lichess cold runs 2–3, incremental, `--only-check` and `--force-jit` ran while another workload pushed the load average to 3–10, so those numbers are too high. Lichess cold run 1 (load 2) took 89.2 s, and the phase shares are similar on every run.
- **The `--force-jit` result is a single run** for each project.
- **The census is not a random sample.** I chose well-known repos that commit a lockfile; many do not (spotube, flutter/samples, ReVanced, aves). Builders found through a workspace-root lockfile may include transitive ones.
- **"Latest major"** compares only the first version number (or the second, for 0.x versions). Byte-identical output almost certainly needs exact minor or patch matching.
- **My ceiling estimate assumes** a Go generator that needs little or no type resolution, plus a Go port of dart_style. I did not measure how much resolution json_serializable, freezed or mockito actually need. mockito needs the full type hierarchy of every mocked class, including Flutter SDK types.
- **Pub cache:** dependency downloads (a cold pub cache) were not measured. Real CI pays for those too, unless it caches them.
