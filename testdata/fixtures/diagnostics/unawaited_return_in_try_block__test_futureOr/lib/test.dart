import 'dart:async';

Future<int> foo(FutureOr<int> v) async {
  try {
    return v;
  } catch (_) {}
  return v;
}
