import 'package:meta/meta.dart';

@useResult
String foo() => '';

void main() {
  foo().toString();
}
