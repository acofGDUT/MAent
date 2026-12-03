import React from 'react';
import { motion } from 'motion/react';
import { Sparkles, Map, Compass, Sword } from 'lucide-react';

export function MainApp() {
  return (
    <motion.div 
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      transition={{ duration: 1, delay: 0.5 }}
      className="min-h-screen bg-slate-50 text-slate-900 font-sans"
    >
      <header className="h-16 border-b border-slate-200 bg-white/80 backdrop-blur-md fixed top-0 w-full z-10 flex items-center justify-between px-6">
        <div className="flex items-center gap-2">
          <Compass className="w-6 h-6 text-indigo-600" />
          <span className="font-bold text-xl tracking-tight">Teyvat Explore</span>
        </div>
        <nav className="hidden md:flex gap-6 text-sm font-medium text-slate-600">
          <a href="#" className="hover:text-indigo-600 transition-colors">World Map</a>
          <a href="#" className="hover:text-indigo-600 transition-colors">Characters</a>
          <a href="#" className="hover:text-indigo-600 transition-colors">Artifacts</a>
          <a href="#" className="hover:text-indigo-600 transition-colors">Events</a>
        </nav>
        <div className="w-8 h-8 rounded-full bg-indigo-100 flex items-center justify-center text-indigo-600 font-bold text-xs">
          TR
        </div>
      </header>

      <main className="pt-24 px-6 max-w-7xl mx-auto pb-12">
        <section className="mb-12">
          <h1 className="text-4xl font-bold mb-4 text-slate-900">Welcome back, Traveler.</h1>
          <p className="text-slate-500 text-lg max-w-2xl">
            The stars have aligned once more. Your journey continues through the mysterious lands.
          </p>
        </section>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          {[
            { title: "Daily Commissions", icon: Sword, color: "bg-rose-100 text-rose-600", count: "4/4 Available" },
            { title: "Expeditions", icon: Map, color: "bg-emerald-100 text-emerald-600", count: "All Completed" },
            { title: "Resin Status", icon: Sparkles, color: "bg-amber-100 text-amber-600", count: "160/160 Full" },
          ].map((item, i) => (
            <motion.div
              key={i}
              initial={{ y: 20, opacity: 0 }}
              animate={{ y: 0, opacity: 1 }}
              transition={{ delay: 0.8 + (i * 0.1) }}
              className="bg-white rounded-xl p-6 shadow-sm border border-slate-100 hover:shadow-md transition-shadow"
            >
              <div className={`w-12 h-12 rounded-lg ${item.color} flex items-center justify-center mb-4`}>
                <item.icon className="w-6 h-6" />
              </div>
              <h3 className="font-semibold text-lg mb-1">{item.title}</h3>
              <p className="text-slate-500">{item.count}</p>
            </motion.div>
          ))}
        </div>

        <section className="mt-12">
          <h2 className="text-2xl font-bold mb-6">Recent Discoveries</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
            {[1, 2, 3, 4].map((n) => (
              <div key={n} className="aspect-video bg-slate-200 rounded-lg animate-pulse" />
            ))}
          </div>
        </section>
      </main>
    </motion.div>
  );
}
