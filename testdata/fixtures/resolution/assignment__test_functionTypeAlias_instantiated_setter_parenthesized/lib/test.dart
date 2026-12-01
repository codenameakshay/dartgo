typedef Fn<T> = void Function(T);
extension E on Type {
  set foo(int value) {}
}
void f() {
  (Fn<int>).foo = 1;
}
