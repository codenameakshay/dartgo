import 'a.dart';

enum B {
  v;
  foo(a) => 0;
}

augment enum B implements A {}
