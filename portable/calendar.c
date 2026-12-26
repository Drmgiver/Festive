/* SPDX-License-Identifier: GPL-3.0-only
 * Copyright (C) 2026 Festive contributors
 */
#include "calendar.h"
static int leap(int y) {return y%4==0 && (y%100!=0 || y%400==0);}
static int month_days(int y,int m) {
 static const int days[]={31,28,31,30,31,30,31,31,30,31,30,31};
 return m<1||m>12?0:days[m-1]+(m==2&&leap(y));
}
int festive_valid_date(festive_date d){
 return d.year>=1583 && d.year<=9999 && d.month>=1 && d.month<=12 && d.day>=1 && d.day<=month_days(d.year,d.month);
}
int festive_weekday(festive_date d){
 static const int offset[]={0,3,2,5,0,3,5,1,4,6,2,4};
 long y;
 if(!festive_valid_date(d))return -1;
 y=d.year-(d.month<3);
 return (int)((y+y/4-y/100+y/400+offset[d.month-1]+d.day)%7);
}
int festive_easter(int y,festive_date *out){
 int a,b,c,d,e,f,g,h,i,k,l,m,n;
 if(!out||y<1583||y>9999)return 0;
 a=y%19;b=y/100;c=y%100;d=b/4;e=b%4;f=(b+8)/25;g=(b-f+1)/3;h=(19*a+b-d-g+15)%30;i=c/4;k=c%4;l=(32+2*e+2*i-h-k)%7;m=(a+11*h+22*l)/451;n=h+l-7*m+114;
 out->year=y;out->month=n/31;out->day=n%31+1;return 1;
}
static festive_date shift(festive_date d,int n){
 while(n>0){d.day++;if(d.day>month_days(d.year,d.month)){d.day=1;if(++d.month>12){d.month=1;d.year++;}}--n;}
 while(n<0){d.day--;if(d.day<1){if(--d.month<1){d.month=12;d.year--;}d.day=month_days(d.year,d.month);}++n;}
 return d;
}
static int eq(festive_date a,festive_date b){return a.year==b.year&&a.month==b.month&&a.day==b.day;}
int festive_rule_valid(festive_rule r){
 festive_date d;
 switch(r.kind){
 case FESTIVE_FIXED:d.year=2000;d.month=r.a;d.day=r.b;return r.c==0&&festive_valid_date(d);
 case FESTIVE_WEEKDAY:return r.a>=1&&r.a<=12&&r.b>=0&&r.b<=6&&(r.c==-1||(r.c>=1&&r.c<=5));
 case FESTIVE_EASTER:return r.a>=-100&&r.a<=100&&r.b==0&&r.c==0;
 case FESTIVE_DATED:d.year=r.a;d.month=r.b;d.day=r.c;return festive_valid_date(d);
 default:return 0;
 }
}
int festive_matches(festive_rule r,festive_date d){
 festive_date t;
 if(!festive_valid_date(d)||!festive_rule_valid(r))return 0;
 switch(r.kind){
 case FESTIVE_FIXED:return d.month==r.a&&d.day==r.b;
 case FESTIVE_WEEKDAY:
  if(d.month!=r.a||festive_weekday(d)!=r.b)return 0;
  return r.c==-1?(d.day+7>month_days(d.year,d.month)):((d.day-1)/7+1==r.c);
 case FESTIVE_EASTER:
  if(!festive_easter(d.year,&t))return 0;
  if(eq(shift(t,r.a),d))return 1;
  if(d.year<9999&&festive_easter(d.year+1,&t)&&eq(shift(t,r.a),d))return 1;
  return d.year>1583&&festive_easter(d.year-1,&t)&&eq(shift(t,r.a),d);
 case FESTIVE_DATED:return d.year==r.a&&d.month==r.b&&d.day==r.c;
 default:return 0;
 }
}
