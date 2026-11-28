import 'package:meta/meta.dart';
@immutable
class C {
  final String _a; // ignore: unused_field
  C(int a) : _a = a.toString();
}
