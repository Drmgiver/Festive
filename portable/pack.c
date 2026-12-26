/* SPDX-License-Identifier: GPL-3.0-only
 * Copyright (C) 2026 Festive contributors
 */
#include "pack.h"
static int equal(const char *a,const char *b){while(*a&&*a==*b){a++;b++;}return *a==*b;}
static int field(char *dst,int cap,const char *src,int id){
 int n=0;unsigned char c;
 if(!*src)return 0;
 while((c=(unsigned char)*src++)!=0){
  if(n>=cap-1||c<32||c==127)return 0;
  if(id&&!((c>='a'&&c<='z')||(c>='0'&&c<='9')||(n>0&&c=='-')))return 0;
  dst[n++]=(char)c;
 }
 dst[n]=0;return 1;
}
static int split(char *line,char **fields,int max){
 int count=1;fields[0]=line;
 for(;*line;line++){if(*line=='\t'){if(count==max)return 0;*line=0;fields[count++]=line+1;}}
 return count==max;
}
static int number(const char *s,int *out){
 int neg=0,n=0,digits=0;
 if(*s=='-'){neg=1;s++;}
 while(*s){if(*s<'0'||*s>'9'||digits++>=4)return 0;n=n*10+(*s++-'0');}
 if(digits==0)return 0;
 *out=neg?-n:n;return 1;
}
int festive_pack_header(char *line,festive_pack *out){
 char *f[4];
 return split(line,f,4)&&equal(f[0],"FESTIVE1")&&field(out->id,64,f[1],1)&&field(out->name,128,f[2],0)&&number(f[3],&out->valid_year)&&(out->valid_year==0||(out->valid_year>=1583&&out->valid_year<=9999));
}
int festive_event_line(char *line,festive_event *out){
 char *f[7];
 if(!split(line,f,7)||!field(out->id,64,f[0],1)||!number(f[2],&out->rule.a)||!number(f[3],&out->rule.b)||!number(f[4],&out->rule.c)||!field(out->title,128,f[5],0)||!field(out->message,512,f[6],0))return 0;
 if(equal(f[1],"fixed"))out->rule.kind=FESTIVE_FIXED;
 else if(equal(f[1],"weekday"))out->rule.kind=FESTIVE_WEEKDAY;
 else if(equal(f[1],"easter"))out->rule.kind=FESTIVE_EASTER;
 else if(equal(f[1],"date"))out->rule.kind=FESTIVE_DATED;
 else return 0;
 return festive_rule_valid(out->rule);
}
int festive_parse_date(const char *s,festive_date *out){
 int i,a[8],n=0;
 for(i=0;i<10;i++){
  if(!s[i])return 0;
  if(i==4||i==7){if(s[i]!='-')return 0;}
  else {if(s[i]<'0'||s[i]>'9')return 0;a[n++]=s[i]-'0';}
 }
 if(s[10])return 0;
 out->year=a[0]*1000+a[1]*100+a[2]*10+a[3];out->month=a[4]*10+a[5];out->day=a[6]*10+a[7];
 return festive_valid_date(*out);
}
