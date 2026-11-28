import 'package:meta/meta.dart';
@immutable
class C {
  final bool f;
  C(bool? f) : f = f ?? f == null;
}
