
NODES = [
    {   name: "master1-sop-a63a",
        ip: "192.168.56.10",
        memory: 1024,
        cpus: 1
    },
]

Vagrant.configure("2") do |config|
    config.vm.box = "bento/ubuntu-24.04"

    config.vm.synced_folder ".", "/vagrant", disabled: true

    NODES.each do |node|
        config.vm.define node[:name] do |server|
            server.vm.hostname = node[:name]
            server.vm.network "private_network", ip: node[:ip]

            server.vm.provider "virtualbox" do |vb|
                vb.name = "#{node[:name]}"
                vb.memory = node[:memory]
                vb.cpus = node[:cpus]
            end

            if node == NODES.last
                server.vm.provision "ansible" do |ansible|
                    ansible.playbook = "ansible/playbook.yml"
                    ansible.limit = "all"
                end
            end
        end
    end
end
