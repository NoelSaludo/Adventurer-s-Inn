'use client';
import Link from 'next/link';
import { FormEvent, Suspense, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import { supabase } from '../../lib/supabase';

function LoginForm(){
  const router=useRouter(); const params=useSearchParams(); const signup=params.get('mode')==='signup';
  const [error,setError]=useState(''); const [message,setMessage]=useState(''); const [loading,setLoading]=useState(false);
  async function submit(e:FormEvent<HTMLFormElement>){e.preventDefault();setError('');setMessage('');setLoading(true);const form=new FormData(e.currentTarget);const email=String(form.get('email'));const password=String(form.get('password'));
    if(!supabase){setError('Supabase is not configured. Add the public Supabase environment variables first.');setLoading(false);return}
    const result=signup?await supabase.auth.signUp({email,password}):await supabase.auth.signInWithPassword({email,password});
    if(result.error){setError(signup?'Unable to create the account. Check your details and try again.':'Invalid email or password.');setLoading(false);return}
    if(signup){setMessage('Account created. Check your email if confirmation is enabled, then sign in.');setLoading(false);return} router.replace('/explore');
  }
  return <main className="tourist-login-page"><Link href="/" className="cover-brand"><span className="cover-mark">✦</span><strong>Adventurer&apos;s Inn</strong></Link><section className="tourist-login-card"><p className="eyebrow">TOURIST ACCOUNT</p><h1>{signup?'Start exploring.':'Welcome back.'}</h1><p>{signup?'Create an account to keep your stays and bookings together.':'Sign in to keep your stays and bookings together.'}</p><form onSubmit={submit}><label>Email address<input name="email" type="email" required placeholder="you@example.com"/></label><label>Password<input name="password" type="password" minLength={6} required placeholder="••••••••"/></label><button className="cover-primary" type="submit" disabled={loading}>{loading?'Please wait…':signup?'Create account':'Sign in'} <span>→</span></button>{error&&<p className="login-error">{error}</p>}{message&&<p className="login-note">{message}</p>}</form><Link href={signup?'/login':'/login?mode=signup'} className="cover-account-link">{signup?'Already have an account? Sign in':'New here? Create an account'}</Link><Link href="/" className="back-link">← Back to Adventurer&apos;s Inn</Link></section></main>
}
export default function TouristLoginPage(){return <Suspense fallback={<main className="tourist-login-page"/>}><LoginForm/></Suspense>}
