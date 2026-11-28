import 'package:meta/meta.dart';

class A {
  @mustBeOverridden
  void operator -() {}
}

class B extends A {}
