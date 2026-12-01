import 'package:meta/meta.dart';

@useResult
bool foo() => true;

bool f() {
  return !foo();
}
