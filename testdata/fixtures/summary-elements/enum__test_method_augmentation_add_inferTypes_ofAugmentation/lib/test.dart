import 'a.dart';
enum B implements A {
  v
}

augment enum B {;
  foo(a) => 0;
}
