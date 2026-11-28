// @dart = 3.4
// (pre wildcard-variables)

class C {
  String _() => '';
  m() {
    print(_);
    print(_());
  }
}
