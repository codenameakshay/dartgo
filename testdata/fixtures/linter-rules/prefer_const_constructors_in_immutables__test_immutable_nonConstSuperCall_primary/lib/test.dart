import 'package:meta/meta.dart';
class C {}
@immutable
class D(final int i) extends C {
  this : super();
}
