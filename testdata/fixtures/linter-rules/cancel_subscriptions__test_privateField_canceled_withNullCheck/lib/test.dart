import 'dart:async';
class C<T> {
  StreamSubscription<T>? subscription;
  void unsubscribe() {
    if (subscription != null) {
      subscription!.cancel();
      subscription = null;
    }
  }
}
