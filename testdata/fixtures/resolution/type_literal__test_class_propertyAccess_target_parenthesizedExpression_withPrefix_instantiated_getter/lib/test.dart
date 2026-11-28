import 'a.dart' as a;

void bar() {
  (a.C<int>).foo;
}

extension E on Type {
  int get foo => 0;
}
