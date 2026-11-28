import 'package:meta/meta.dart';
class C {
  const C();
}
@immutable
class D(final int i) extends C {
  this : super();
}
