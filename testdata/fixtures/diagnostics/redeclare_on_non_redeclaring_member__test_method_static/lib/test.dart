import 'package:meta/meta.dart';

class C {}

extension type E(C c) implements C {
  // No REDECLARE_ON_NON_REDECLARING_MEMBER warning.
  @redeclare
  static void n() {}
}
