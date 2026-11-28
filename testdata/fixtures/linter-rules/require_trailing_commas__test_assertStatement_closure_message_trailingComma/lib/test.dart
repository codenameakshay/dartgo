// @dart = 3.6
// (pre tall-style)

void f() {
  assert(
    () {
      return true;
    }(),
    'Text',
  );
}
