import 'package:meta/meta.dart';
@immutable
class A {}
mixin B {
  int x = 0;
}
class C = A with B;
