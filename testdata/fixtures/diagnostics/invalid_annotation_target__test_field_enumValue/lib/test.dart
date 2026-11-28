import 'package:meta/meta_meta.dart';

@Target({TargetKind.field})
class A {
  const A();
}

enum E {
  @A()
  one
}
