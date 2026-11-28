import 'package:meta/meta.dart';
mixin M {}

@immutable
class C with M {
  C();
}
