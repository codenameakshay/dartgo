import 'a.dart';

mixin B implements A {}
enum E with B, A {
  v
}
