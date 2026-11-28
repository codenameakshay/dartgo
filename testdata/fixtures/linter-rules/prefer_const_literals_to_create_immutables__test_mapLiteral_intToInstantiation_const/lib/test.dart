import 'package:meta/meta.dart';
@immutable
class C {
  const C(Object? p);
}
var x = C({1: const C(null)});
