import 'a.dart' as a;

void bar() {
  (a.C<int>).foo = 7;
}

extension E on Type {
  set foo(int value) {}
}
