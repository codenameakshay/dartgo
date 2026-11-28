import 'package:meta/meta.dart';

@doNotStore
String? get v => '';

void f() {
  // ignore: unused_local_variable
  final g = v ?? v;
}
