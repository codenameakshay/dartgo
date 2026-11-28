import 'package:meta/meta.dart';
class A {
  int x = 0;
}
mixin B {}
@immutable
class C = A with B;
