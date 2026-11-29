import 'package:flutter/widgets.dart';

class MyWidget extends StatefulWidget {
  @override
  MyState createState() {
    return MyState()..field = 0;
  }
}

class MyState extends State<MyWidget> {
  int field = 0;

  late BuildContext context;
  bool get mounted => false;
  Widget build(_) => MyWidget();
}
