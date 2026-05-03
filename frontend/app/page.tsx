import Link from 'next/link';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { ClipboardList, BookOpen, Zap, ArrowRight } from 'lucide-react';

export default function HomePage() {
  return (
    <main className="min-h-screen bg-background">
      {/* Hero Section */}
      <div className="container mx-auto px-4 py-16 lg:py-24">
        <div className="flex flex-col items-center text-center space-y-8">
          <div className="space-y-4 max-w-3xl">
            <h1 className="text-4xl font-bold tracking-tight lg:text-5xl">
              Incident Dashboard
            </h1>
            <p className="text-xl text-foreground-secondary max-w-2xl mx-auto">
              AI-powered incident management system with intelligent skill matching 
              and real-time collaboration for your operations team.
            </p>
          </div>
          
          <div className="flex gap-4">
            <Link href="/(dashboard)/incidents">
              <Button size="lg" className="gap-2">
                <ClipboardList className="h-5 w-5" />
                View Incidents
                <ArrowRight className="h-4 w-4" />
              </Button>
            </Link>
            <Link href="/(auth)/login">
              <Button variant="secondary" size="lg">
                Sign In
              </Button>
            </Link>
          </div>
        </div>
      </div>

      {/* Features Section */}
      <section className="bg-background-secondary py-16 lg:py-24">
        <div className="container mx-auto px-4">
          <h2 className="text-3xl font-bold text-center mb-12">Key Features</h2>
          
          <div className="grid md:grid-cols-2 lg:grid-cols-3 gap-6 max-w-6xl mx-auto">
            <Card className="hover:shadow-card-hover transition-shadow duration-200">
              <CardHeader>
                <div className="w-12 h-12 bg-status-open/10 rounded-lg flex items-center justify-center mb-4">
                  <ClipboardList className="h-6 w-6 text-status-open" />
                </div>
                <CardTitle>Incident Management</CardTitle>
              </CardHeader>
              <CardContent>
                <CardDescription className="text-base">
                  Track and manage incidents with real-time status updates, 
                  priority handling, and automated escalation workflows.
                </CardDescription>
              </CardContent>
            </Card>

            <Card className="hover:shadow-card-hover transition-shadow duration-200">
              <CardHeader>
                <div className="w-12 h-12 bg-accent/10 rounded-lg flex items-center justify-center mb-4">
                  <BookOpen className="h-6 w-6 text-accent" />
                </div>
                <CardTitle>Skill Matching</CardTitle>
              </CardHeader>
              <CardContent>
                <CardDescription className="text-base">
                  AI-powered skill matching automatically suggests the right 
                  team members based on incident requirements and expertise.
                </CardDescription>
              </CardContent>
            </Card>

            <Card className="hover:shadow-card-hover transition-shadow duration-200">
              <CardHeader>
                <div className="w-12 h-12 bg-priority-urgent/10 rounded-lg flex items-center justify-center mb-4">
                  <Zap className="h-6 w-6 text-priority-urgent" />
                </div>
                <CardTitle>Intelligent Routing</CardTitle>
              </CardHeader>
              <CardContent>
                <CardDescription className="text-base">
                  Automatically route incidents to the appropriate team with 
                  smart prioritization and load balancing across your organization.
                </CardDescription>
              </CardContent>
            </Card>
          </div>
        </div>
      </section>

      {/* Status Section */}
      <section className="container mx-auto px-4 py-16 lg:py-24">
        <div className="max-w-4xl mx-auto text-center">
          <h2 className="text-3xl font-bold mb-8">Incident Status Colors</h2>
          
          <div className="flex flex-wrap justify-center gap-4">
            <div className="flex items-center gap-3 px-6 py-3 bg-status-open-bg border border-status-open-border rounded-lg">
              <span className="status-dot status-dot-open" />
              <span className="font-medium text-status-open">Open</span>
            </div>
            
            <div className="flex items-center gap-3 px-6 py-3 bg-status-investigating-bg border border-status-investigating-border rounded-lg">
              <span className="status-dot status-dot-investigating" />
              <span className="font-medium text-status-investigating">Investigating</span>
            </div>
            
            <div className="flex items-center gap-3 px-6 py-3 bg-status-resolved-bg border border-status-resolved-border rounded-lg">
              <span className="status-dot status-dot-resolved" />
              <span className="font-medium text-status-resolved">Resolved</span>
            </div>
          </div>
          
          <div className="flex flex-wrap justify-center gap-4 mt-6">
            <div className="px-4 py-2 bg-priority-urgent-bg border border-transparent rounded text-sm font-medium text-priority-urgent">
              Urgent Priority
            </div>
            <div className="px-4 py-2 border border-border rounded text-sm font-medium text-foreground-muted">
              Normal Priority
            </div>
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="border-t border-border bg-background-secondary py-8">
        <div className="container mx-auto px-4 text-center text-foreground-muted">
          <p>Incident Dashboard v0.1.0</p>
          <p className="mt-2 text-sm">
            Built with Next.js, TypeScript, and Tailwind CSS
          </p>
        </div>
      </footer>
    </main>
  );
}