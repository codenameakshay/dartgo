// @dart = 3.4
// (pre wildcard-variables)

class C {
  C._();
  m() {
    print(C._);
    print(C._());
  }
}
