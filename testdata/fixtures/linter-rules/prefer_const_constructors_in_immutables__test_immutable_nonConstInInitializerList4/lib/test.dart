import 'package:meta/meta.dart';
@immutable
class C {
  final String _a; // ignore: unused_field
  C(bool a) : _a = '${a ? a : ''}';
}
