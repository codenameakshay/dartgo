// %before-language-feature: wildcard-variables

import 'package:meta/meta.dart';

class C {
  @mustBeOverridden
  void m(int x) {}
}

class A extends C {
  @override
  void m(int _) {}
}
