import 'package:meta/meta_meta.dart';

// ignore: deprecated_member_use
@Target({TargetKind.directive})
class A {
  const A();
}

@A()
class C {}
