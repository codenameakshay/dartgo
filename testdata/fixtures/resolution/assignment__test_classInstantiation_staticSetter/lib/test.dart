class C<T> {
  static set value(int value) {}
}
void f() {
  C<int>.value = 1;
}
