typedef Fn<T> = void Function(T);
extension E on Type {
  int get value => 0;
  set value(int value) {}
}
void f() {
  ++(Fn<int>).value;
}
