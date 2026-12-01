extension E on int {
  T id<T>(T value) => value;
}
void f(int a) {
  a..id(0).toString();
}
