import 'package:meta/meta.dart';
@immutable
class A {}
mixin B {
  int x = 0;
}
class C extends A with B {}
