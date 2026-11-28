import 'package:meta/meta.dart';

class C {}

class D implements C {
  // No REDECLARE_ON_NON_REDECLARING_MEMBER warning.
  @redeclare
  void n() {}
}
