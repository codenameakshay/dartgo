typedef Fn<T> = void Function(T);
extension E on Type {
  int get foo => 0;
  set foo(int value) {}
}
void f() {
  Fn<int>.foo += 1;
}
