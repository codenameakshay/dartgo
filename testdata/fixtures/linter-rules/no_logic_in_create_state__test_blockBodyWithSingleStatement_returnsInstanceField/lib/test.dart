import 'package:flutter/widgets.dart';

class MyWidget extends StatefulWidget {
  MyState instance = MyState();
  @override
  MyState createState() {
    return instance;
  }
}

class MyState extends State<MyWidget> {
  int field = 0;

  late BuildContext context;
  bool get mounted => false;
  Widget build(_) => MyWidget();
}
