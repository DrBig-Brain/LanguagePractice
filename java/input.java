import java.util.Scanner;

class Main{
    public static void main(String[] args){
        Scanner sc = new Scanner(System.in);
        String s;
        int n;
        float f;
        int ff;

        s = sc.nextLine();
        n = sc.nextInt();
        f = sc.nextFloat();

        ff = (int) f;

        System.out.println(s);
        System.out.print(n);
        System.out.print(ff);
    }
}