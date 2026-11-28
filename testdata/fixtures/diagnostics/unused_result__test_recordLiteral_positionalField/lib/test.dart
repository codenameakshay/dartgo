import 'package:meta/meta.dart';

class C {
  (bool, bool) m() {
    return (true, methodWithAnnotation());
  }

  @useResult
  bool methodWithAnnotation() => true;
}
