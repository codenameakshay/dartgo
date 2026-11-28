import 'package:meta/meta_meta.dart';

@Target({TargetKind.parameter})
class A {
  const A();
}

extension type const E(@A() int x) {}
