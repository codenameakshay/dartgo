import 'package:meta/meta.dart';
@immutable
class A {
  const A();
}
class B implements A {
  const B.named();
}
