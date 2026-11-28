import 'package:meta/meta.dart';
@immutable
class C {
  factory C() = C.named;
  const C.named();
}
