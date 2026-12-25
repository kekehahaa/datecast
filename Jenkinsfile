
pipeline {
    agent any

    options {
        disableConcurrentBuilds()
        skipDefaultCheckout(true)
        timeout(time: 30, unit: 'MINUTES')
        buildDiscarder(logRotator(numToKeepStr: '5'))
    }

    triggers { pollSCM('H/5 * * * *') }

    environment {
        SSH_KEY = credentials('datecast-ssh')
        KNOWN_HOSTS = credentials('datecast-hosts')
    }

    stages {
        stage('Checkout') {
            steps {
                retry(3) { checkout scm }
            }
        }

        stage('Lint and tests') {
            steps { sh 'bash ci/pipeline.sh check' }
        }

        stage('Build') {
            steps { sh 'bash ci/pipeline.sh build' }
        }

        stage('Deploy') {
            steps {
                withCredentials([file(credentialsId: 'datecast-env', variable: 'DEPLOY_ENV')]) {
                    sh 'bash ci/pipeline.sh deploy'
                }
            }
        }

        stage('Smoke') {
            steps { sh 'bash ci/pipeline.sh smoke' }
        }
    }
}
