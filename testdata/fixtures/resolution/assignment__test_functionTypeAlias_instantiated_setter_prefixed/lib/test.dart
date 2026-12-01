import 'a.dart' as a;
extension E on Type {
  set foo(int value) {}
}
void f() {
  a.Fn<int>.foo = 1;
}
