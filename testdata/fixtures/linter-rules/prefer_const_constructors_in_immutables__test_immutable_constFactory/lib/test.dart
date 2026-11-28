import 'package:meta/meta.dart';
@immutable
class C {
  const factory C() = C.named;
  const C.named();
}
