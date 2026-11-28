import 'dart:async';

void baz(String path) {
  foo(() {                // This should trigger
    unawaited(foo(() {    // This should _not_ trigger
      unawaited(bar());   // This should _not_ trigger
      bar();              // This should trigger
    }));
  });
}

Future<void> foo(void Function() f) async {}
Future<void> bar() async {}
