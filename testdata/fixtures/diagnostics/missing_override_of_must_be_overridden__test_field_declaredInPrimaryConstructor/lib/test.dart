import 'package:meta/meta.dart';

class A(@mustBeOverridden var int f);

class B(super.f) extends A {}
