import 'dart:core' as core;
core.Set<core.Object> f(core.bool b) {
  return {if (b) core.int else core.Never};
}
