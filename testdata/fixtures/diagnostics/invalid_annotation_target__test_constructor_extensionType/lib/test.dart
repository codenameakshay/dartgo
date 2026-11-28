import 'package:meta/meta_meta.dart';

@Target({TargetKind.constructor})
class A {
  const A();
}

@A()
extension type C(int i);
