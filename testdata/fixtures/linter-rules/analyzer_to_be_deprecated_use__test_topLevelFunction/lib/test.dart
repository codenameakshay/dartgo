import 'to_be_deprecated.dart';

@ToBeDeprecated()
void foo() {}

void bar() {
  foo();
}
