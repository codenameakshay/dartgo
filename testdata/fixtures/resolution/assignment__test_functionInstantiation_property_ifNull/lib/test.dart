T identity<T>(T value) => value;
extension E on int Function(int) {
  int? get value => null;
  set value(int? value) {}
}
void f() {
  identity<int>.value ??= 1;
}
