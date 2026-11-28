import 'package:meta/meta.dart';

class A {
  @doNotStore
  A();

  String getA() {
    return A();
  }
}
