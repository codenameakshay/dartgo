import 'package:meta/meta.dart';

class C {
  ({bool ok, bool value}) m() {
    return (ok: true, value: methodWithAnnotation());
  }

  @useResult
  bool methodWithAnnotation() => true;
}
